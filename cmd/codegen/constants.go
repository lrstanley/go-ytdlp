// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

// noOverrideIDs are flag IDs that are not intended to override other flags with
// the same ID.
var noOverrideIDs = []string{
	"js_runtimes",
}

// ignoredFlags are flags that are not intended to be used by the end-user and/or
// don't make sense in a binding library scenario.
//
//   - https://github.com/yt-dlp/yt-dlp/blob/master/README.md#developer-options
var ignoredFlags = []string{
	"--alias",                       // Higher-level abstraction, that go-ytdlp can do directly.
	"--allow-unplayable-formats",    // Not intended to be used by the end-user.
	"--help",                        // Not needed.
	"--load-pages",                  // Not intended to be used by the end-user.
	"--no-allow-unplayable-formats", // Not intended to be used by the end-user.
	"--test",                        // Not intended to be used by the end-user.
	"--format-sort-reset",           // We already handle the same logic that this flag does, internally.
}

// deprecatedFlags are flags that are deprecated (but still work), and should be replaced
// with alternatives (in most cases).
//
//   - https://github.com/yt-dlp/yt-dlp/blob/master/README.md#old-aliases
//   - https://github.com/yt-dlp/yt-dlp/blob/master/README.md#no-longer-supported
//   - https://github.com/yt-dlp/yt-dlp/blob/master/README.md#sponskrub-options
var deprecatedFlags = [][]string{
	{"--all-formats", "Use [Command.Format] with `all` as an argument."},
	{"--all-subs", "Use [Command.SubLangs] with `all` as an argument, in addition to [Command.WriteSubs]."},
	{"--autonumber-size", "Use string formatting, e.g. `%(autonumber)03d`."},
	{"--autonumber-start", "Use internal field formatting like `%(autonumber+NUMBER)s`."},
	{"--break-on-reject", "Use [Command.BreakMatchFilters] instead."},
	{"--clean-infojson", "Use [Command.CleanInfoJson] instead."},
	{"--exec-before-download", "Use [Command.Exec] with `before_dl:CMD` as an argument."},
	{"--force-generic-extractor", "Use [Command.UseExtractors] with `generic,default` as an argument."},
	{"--force-write-download-archive", "Use [Command.ForceWriteArchive] instead."},
	{"--geo-bypass-country", "Use [Command.XFF] with `CODE` as an argument."},
	{"--geo-bypass-ip-block", "Use [Command.XFF] with `IP_BLOCK` as an argument."},
	{"--geo-bypass", "Use [Command.XFF] with `default` as an argument."},
	{"--get-description", "Use [Command.Print] with `description` as an argument."},
	{"--get-duration", "Use [Command.Print] with `duration_string` as an argument."},
	{"--get-filename", "Use [Command.Print] with `filename` as an argument."},
	{"--get-format", "Use [Command.Print] with `format` as an argument."},
	{"--get-id", "Use [Command.Print] with `id` as an argument."},
	{"--get-thumbnail", "Use [Command.Print] with `thumbnail` as an argument."},
	{"--get-title", "Use [Command.Print] with `title` as an argument."},
	{"--get-url", "Use [Command.Print] with `urls` as an argument."},
	{"--hls-prefer-ffmpeg", "Use [Command.Downloader] with `m3u8:ffmpeg` as an argument."},
	{"--hls-prefer-native", "Use [Command.Downloader] with `m3u8:native` as an argument."},
	{"--id", "Use [Command.Output] with `%(id)s.%(ext)s` as an argument."},
	{"--list-formats-as-table", "Use [Command.ListFormatsAsTable] or [Command.CompatOptions] with `-list-formats` as an argument."},
	{"--list-formats-old", "Use [Command.CompatOptions] with `list-formats` as an argument."},
	{"--list-formats", "Use [Command.Print] with `formats_table` as an argument."},
	{"--list-thumbnails", "Call [Command.Print] twice, once with `thumbnails_table` as an argument, then with `playlist:thumbnails_table` as an argument."},
	{"--match-title", "Use [Command.MatchFilters] instead (e.g. `title ~= (?i)REGEX`)."},
	{"--max-views", "Use [Command.MatchFilters] instead (e.g. `view_count <=? COUNT`)."},
	{"--metadata-from-title", "Use [Command.ParseMetadata] with `%(title)s:FORMAT` as an argument."},
	{"--min-views", "Use [Command.MatchFilters] instead (e.g. `view_count >=? COUNT`)."},
	{"--no-clean-infojson", "Use [Command.NoCleanInfoJson] instead."},
	{"--no-colors", "Use [Command.Color] with `no_color` as an argument."},
	{"--no-exec-before-download", "Use [Command.NoExec] instead."},
	{"--no-geo-bypass", "Use [Command.XFF] with `never` as an argument."},
	{"--no-playlist-reverse", "It is now the default behavior."},
	{"--no-split-tracks", "Use [Command.NoSplitChapters] instead."},
	{"--no-write-srt", "Use [Command.NoWriteSubs] instead."},
	{"--playlist-end", "Use [Command.PlaylistItems] with `:<your-number>` as an argument."},
	{"--playlist-reverse", "Use [Command.PlaylistItems] with `::-1` as an argument."},
	{"--playlist-start", "Use [Command.PlaylistItems] with `<your-number>:` as an argument."},
	{"--prefer-unsecure", "Use [Command.PreferInsecure] instead."},
	{"--rate-limit", "Use [Command.LimitRate] instead."},
	{"--referer", "Use [Command.AddHeaders] instead (e.g. `Referer:URL`)."},
	{"--reject-title", "Use [Command.MatchFilters] instead (e.g. `title !~= (?i)REGEX`)."},
	{"--split-tracks", "Use [Command.SplitChapters] instead."},
	{"--trim-file-names", "Use [Command.TrimFilenames] instead."},
	{"--user-agent", "Use [Command.AddHeaders] instead (e.g. `User-Agent:UA`)."},
	{"--write-srt", "Use [Command.WriteSubs] instead."},
	{"--yes-overwrites", "Use [Command.ForceOverwrites] instead."},
}

var linkableFlags = map[string][]OptionURL{
	"--audio-multistreams": {{Name: "Format Selection", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#format-selection"}},
	"--compat-options":     {{Name: "Compatibility Options", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#differences-in-default-behavior"}},
	"--concat-playlist":    {{Name: "Output Template", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#output-template"}},
	"--dump-json":          {{Name: "Output Template", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#output-template"}},
	"--extractor-args":     {{Name: "Extractor Arguments", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#extractor-arguments"}},
	"--format-sort-force":  {{Name: "Sorting Formats", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#sorting-formats"}},
	"--format-sort": {
		{Name: "Sorting Formats", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#sorting-formats"},
		{Name: "Format Selection Examples", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#format-selection-examples"},
	},
	"--format": {
		{Name: "Format Selection", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#format-selection"},
		{Name: "Filter Formatting", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#filtering-formats"},
		{Name: "Format Selection Examples", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#format-selection-examples"},
	},
	"--output": {{Name: "Output Template", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#output-template"}},
	"--parse-metadata": {
		{Name: "Modifying Metadata", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#modifying-metadata"},
		{Name: "Modifying Metadata Examples", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#modifying-metadata-examples"},
	},
	"--replace-in-metadata": {
		{Name: "Modifying Metadata", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#modifying-metadata"},
		{Name: "Modifying Metadata Examples", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#modifying-metadata-examples"},
	},
	"--split-chapters":     {{Name: "Output Template", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#output-template"}},
	"--update-to":          {{Name: "Update Notes", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#update"}},
	"--update":             {{Name: "Update Notes", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#update"}},
	"--video-multistreams": {{Name: "Format Selection", URL: "https://github.com/yt-dlp/yt-dlp/blob/{version}/README.md#format-selection"}},
}

// knownExecutable are dest or flag names that are executable (override the default url input).
var knownExecutable = []string{
	"--update-to",
	"--update",
	"--version",
	"list_extractor_descriptions",
	"list_extractors",
	"print_help",
}

// knownUnsafeFlags are flags which are known to be unsafe to set from untrusted
// input (e.g. FlagConfig JSON from an HTTP request), mapped to the reason why.
// This is a best-effort list, and doesn't need to include executable flags
// (e.g. --update-to), as they can't be set through FlagConfig. Entries for flags
// that no longer exist only log a warning, so they don't break automated updates.
var knownUnsafeFlags = map[string]string{
	// Run arbitrary commands, binaries or code.
	"--exec":                 "runs arbitrary commands",
	"--exec-before-download": "runs arbitrary commands",
	"--netrc-cmd":            "runs arbitrary commands",
	"--ffmpeg-location":      "runs an arbitrary ffmpeg binary",
	"--js-runtimes":          "runs an arbitrary JavaScript runtime binary",
	"--downloader":           "runs an arbitrary external downloader binary",
	"--downloader-args":      "passes arbitrary arguments to external downloaders, which can run commands",
	"--postprocessor-args":   "passes arbitrary arguments to post-processors (e.g. ffmpeg), which can read and write arbitrary files",
	"--plugin-dirs":          "loads plugins (Python code) from arbitrary directories",
	"--use-postprocessor":    "enables plugin post-processors with arbitrary arguments",
	"--remote-components":    "allows fetching remote components which are executed",

	// Load additional options.
	"--config-locations": "loads additional options from arbitrary files",

	// Read local files or credentials.
	"--batch-file":             "reads arbitrary files",
	"--load-info-json":         "reads arbitrary files",
	"--enable-file-urls":       "allows reading arbitrary local files through file:// URLs",
	"--netrc-location":         "reads credentials from arbitrary files",
	"--cookies-from-browser":   "uses cookies from browsers on the host",
	"--cookies":                "reads from and writes to arbitrary files",
	"--client-certificate":     "reads arbitrary files, and uses them as client certificates",
	"--client-certificate-key": "reads arbitrary files, and uses them as client certificate keys",

	// Write or delete files at arbitrary paths.
	"--output":                "writes files to arbitrary paths",
	"--paths":                 "writes files to arbitrary paths",
	"--output-na-placeholder": "can inject path components (e.g. \"..\") into output paths",
	"--print-to-file":         "writes to arbitrary files",
	"--download-archive":      "writes to arbitrary files",
	"--cache-dir":             "writes to arbitrary directories",
	"--rm-cache-dir":          "deletes the cache directory",

	// Redirect or weaken network traffic.
	"--proxy":                  "sends traffic (including cookies and credentials) through an arbitrary proxy",
	"--geo-verification-proxy": "sends traffic through an arbitrary proxy",
	"--sponsorblock-api":       "sends requests to an arbitrary URL",
	"--no-check-certificates":  "disables TLS certificate validation",
}

// knownAllowsMultiple are dest or flag names that allow being invoked multiple times.
var knownAllowsMultiple = []string{
	"--paths",
	"--progress-template",
}

var disallowedNames = []string{
	"",
	"type",
	"any",
	"str",
	"int",
	"int32",
	"int64",
	"float",
	"float32",
	"float64",
	"bool",
	"true",
	"false",
	"none",
}
