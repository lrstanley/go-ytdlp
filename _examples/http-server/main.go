// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lrstanley/go-ytdlp"
	sloghttp "github.com/samber/slog-http"
)

// Example curl call:
//   $ curl -sS \
//         -H "Content-Type: application/json" \
//         --data @example-request-body.json \
//         http://localhost:8080/download
//
// Security notes, when accepting requests from untrusted clients:
//   - URLs passed to [ytdlp.Command.Run] are always treated as positional
//     arguments, so they can't be used to set flags.
//   - Flags are checked with [ytdlp.FlagConfig.ValidateUntrusted], which rejects
//     flags known to be unsafe (e.g. "exec", "config_locations", "output").
//     This is a best-effort deny-list, so in a real application, prefer only
//     accepting an allow-listed set of flags.
//   - The output template is accepted separately, and must be a single file name
//     (no directories), so files are only written directly inside downloadsPath.
//     Checking for ".." isn't enough, as yt-dlp expands template fields (and
//     their defaults/replacements, e.g. "%(id&..|)s") at download time, but it
//     does sanitize "/" in expanded values. "$" and "%" (other than in "%(")
//     are also rejected, as yt-dlp expands environment variables in the
//     template ("$HOME", and "%HOME%" on Windows), which can add directories
//     or leak values.
//   - Never accept environment variables (e.g. for [ytdlp.Command.SetEnvVar])
//     from untrusted clients, as variables like PATH can be used to run
//     arbitrary commands.

var downloadsPath = "/tmp/ytdlp-downloads"

const defaultOutput = "%(extractor)s - %(title)s.%(ext)s"

// RequestBody is an example of how you might structure a request.
type RequestBody struct {
	Flags  ytdlp.FlagConfig `json:"flags"`
	Output string           `json:"output,omitempty"`
	Args   []string         `json:"args"`
}

type requestBodyJSON struct {
	Flags  jsontext.Value `json:"flags"`
	Output string         `json:"output,omitempty"`
	Args   []string       `json:"args"`
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	logger.Info("creating downloads path", "path", downloadsPath)
	if err := os.MkdirAll(downloadsPath, 0o750); err != nil {
		logger.Error("failed to create downloads path", "error", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/download", postDownload)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      sloghttp.New(logger)(mux),
		ReadTimeout:  120 * time.Second,
		WriteTimeout: 120 * time.Second,
	}

	logger.Info("starting server", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		logger.Error("failed to start server", "error", err)
		os.Exit(1)
	}
}

func jsonError(w http.ResponseWriter, r *http.Request, code int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	data := map[string]any{
		"error": err.Error(),
		"code":  code,
	}

	if flags := ytdlp.JSONParsingFlagErrors(err); len(flags) > 1 {
		data["errors"] = flags
	} else if len(flags) == 1 {
		perr := flags[0]
		data["error"] = perr.Err.Error()
		data["id"] = perr.ID
		data["json_path"] = perr.JSONPath
		data["flag"] = perr.Flag
	}

	if err := json.MarshalWrite(w, &data); err != nil {
		slog.ErrorContext(r.Context(), "failed to encode error", "error", err)
		return
	}
}

func postDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Unmarshal JSON into RequestBody.
	var rawBody requestBodyJSON
	defer r.Body.Close()
	if err := json.UnmarshalRead(r.Body, &rawBody); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	body := RequestBody{
		Output: rawBody.Output,
		Args:   rawBody.Args,
		Flags:  ytdlp.FlagConfig{},
	}
	if len(rawBody.Flags) > 0 {
		warnings, err := body.Flags.UnmarshalJSONWithWarnings(rawBody.Flags)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		for _, warning := range warnings {
			slog.WarnContext(
				r.Context(),
				"flag config compatibility warning",
				"json_path", warning.JSONPath,
				"flag", warning.Flag,
				"id", warning.ID,
				"reason", warning.Reason,
			)
		}
	}

	// 2. Validate flags using [ytdlp.FlagConfig.ValidateUntrusted] (or [ytdlp.FlagConfig.Validate]
	//    if the input is trusted). This must be done before merging in any flags that we set
	//    ourselves, like the output path.
	if err := body.Flags.ValidateUntrusted(); err != nil {
		jsonError(w, r, http.StatusBadRequest, err)
		return
	}

	if body.Output == "" {
		body.Output = defaultOutput
	}
	// "." is local, but filepath.Join would clean it to downloadsPath itself. "%" is
	// only allowed as part of a "%(field)s" reference.
	if !filepath.IsLocal(body.Output) || body.Output == "." ||
		strings.ContainsAny(strings.ReplaceAll(body.Output, "%(", ""), `/\$%`) {
		http.Error(w, "output must be a file name, without any directories or environment variables", http.StatusBadRequest)
		return
	}

	// 3. Validate user provides at least one positional argument (URL). [ytdlp.Command.Run]
	//    always passes these after "--", so they can't be interpreted as flags. Don't use
	//    [ytdlp.Command.RunRaw] with user-provided values.
	if len(body.Args) == 0 {
		http.Error(w, "at least one positional argument is required", http.StatusBadRequest)
		return
	}

	// 4. Use the values to construct and run a yt-dlp command, by calling `Command.SetFlagConfig`,
	//    setting our own flags, and then `Command.Run`.
	cmd := ytdlp.New().
		SetFlagConfig(&body.Flags).
		Output(filepath.Join(downloadsPath, body.Output))

	// print current run flags.
	err := json.MarshalWrite(os.Stdout, cmd.GetFlagConfig(), jsontext.Multiline(true))
	if err != nil {
		slog.ErrorContext(r.Context(), "failed to encode flags", "error", err)
		return
	}

	// 5. Run the command. Ideally, this handler would return a response immediately, with another endpoint
	//    to get the status of the download, and the associated results, as it may take longer to download
	//    than the user is willing to wait, and/or the timeout value would allow.
	result, err := cmd.Run(context.Background(), body.Args...)
	if err != nil {
		jsonError(w, r, http.StatusUnprocessableEntity, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.MarshalWrite(w, result); err != nil {
		slog.ErrorContext(r.Context(), "failed to encode result", "error", err)
		return
	}
}
