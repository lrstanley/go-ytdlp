// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in the
// LICENSE file.

package ytdlp

import (
	"encoding/json/v2"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/lrstanley/go-ytdlp/optiondata"
)

func TestFlagConfigValidateFlattensGroupErrors(t *testing.T) {
	t.Parallel()

	cfg := &FlagConfig{}
	cfg.General.IgnoreErrors = new(true)
	cfg.General.AbortOnError = new(true)
	cfg.Download.SkipUnavailableFragments = new(true)
	cfg.Download.AbortOnUnavailableFragments = new(true)

	err := cfg.Validate()
	flags := JSONParsingFlagErrors(err)
	if len(flags) == 0 {
		t.Fatalf("Validate() = %v, want JSON parsing flag errors", err)
	}

	ids := map[string]int{}
	for _, e := range flags {
		ids[e.ID]++
	}
	if ids["ignoreerrors"] == 0 {
		t.Fatalf("missing general ignoreerrors conflicts: %+v", flags)
	}
	if ids["skip_unavailable_fragments"] == 0 {
		t.Fatalf("missing download skip_unavailable_fragments conflicts: %+v", flags)
	}

	var flagErr *ErrJSONParsingFlag
	if !errors.As(err, &flagErr) {
		t.Fatal("errors.As should find ErrJSONParsingFlag via Unwrap")
	}
	if !errors.Is(err, flags[0]) {
		t.Fatal("errors.Is should match an inner flag error")
	}
}

func TestFlagConfigRepairUnsetsAllConflictIDs(t *testing.T) {
	t.Parallel()

	cfg := &FlagConfig{}
	cfg.General.IgnoreErrors = new(true)
	cfg.General.AbortOnError = new(true)
	cfg.Download.SkipUnavailableFragments = new(true)
	cfg.Download.AbortOnUnavailableFragments = new(true)
	cfg.Filesystem.Output = new("out.%(ext)s")

	warnings := cfg.Repair()
	if len(warnings) == 0 {
		t.Fatal("expected repair warnings")
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("repaired config still invalid: %v", err)
	}
	if cfg.General.IgnoreErrors != nil || cfg.General.AbortOnError != nil {
		t.Fatal("ignoreerrors siblings were not both unset")
	}
	if cfg.Download.SkipUnavailableFragments != nil || cfg.Download.AbortOnUnavailableFragments != nil {
		t.Fatal("skip_unavailable_fragments siblings were not both unset")
	}
	if cfg.Filesystem.Output == nil || *cfg.Filesystem.Output != "out.%(ext)s" {
		t.Fatal("unrelated field was cleared")
	}
}

func TestFlagConfigUnmarshalRepairEmpty(t *testing.T) {
	t.Parallel()

	for _, data := range [][]byte{nil, {}, []byte(""), []byte("  \n")} {
		var cfg FlagConfig
		if _, err := cfg.UnmarshalRepair(data); err != nil {
			t.Fatalf("UnmarshalRepair(%q) err = %v", data, err)
		}
		if err := cfg.Validate(); err != nil {
			t.Fatalf("empty config invalid: %v", err)
		}
	}
}

func TestFlagConfigUnmarshalRepairHardFailLeavesReceiver(t *testing.T) {
	t.Parallel()

	cfg := FlagConfig{Filesystem: FlagsFilesystem{Output: new("keep")}}
	_, err := cfg.UnmarshalRepair([]byte(`[1,2,3]`))
	if err == nil {
		t.Fatal("expected hard fail")
	}
	if cfg.Filesystem.Output == nil || *cfg.Filesystem.Output != "keep" {
		t.Fatal("receiver was modified on hard fail")
	}
}

func TestFlagConfigOverlay(t *testing.T) {
	t.Parallel()

	base := &FlagConfig{}
	base.Filesystem.Output = new("base.%(ext)s")
	base.Filesystem.Continue = new(true)
	base.General.ConfigLocations = []string{"/base.conf"}
	base.Download.Retries = new("3")

	over := &FlagConfig{}
	over.Filesystem.Output = new("over.%(ext)s")
	over.Filesystem.Continue = new(false)
	over.General.ConfigLocations = []string{"/over.conf"}

	got := base.Overlay(over)
	if got.Filesystem.Output == nil || *got.Filesystem.Output != "over.%(ext)s" {
		t.Fatalf("output = %v, want over", got.Filesystem.Output)
	}
	if got.Filesystem.Continue == nil || *got.Filesystem.Continue {
		t.Fatal("continue should be overlay false")
	}
	if got.Download.Retries == nil || *got.Download.Retries != "3" {
		t.Fatal("nil overlay field cleared base retries")
	}
	if len(got.General.ConfigLocations) != 1 || got.General.ConfigLocations[0] != "/over.conf" {
		t.Fatalf("config_locations = %v, want overlay", got.General.ConfigLocations)
	}
	if *base.Filesystem.Output != "base.%(ext)s" {
		t.Fatal("overlay mutated base")
	}

	emptySlice := &FlagConfig{}
	emptySlice.General.ConfigLocations = []string{}
	kept := base.Overlay(emptySlice)
	if len(kept.General.ConfigLocations) != 1 {
		t.Fatal("empty overlay slice wiped base slice")
	}
}

func TestOverlayFlagConfig(t *testing.T) {
	t.Parallel()

	cfg, warnings, err := OverlayFlagConfig(
		[]byte(`{"filesystem":{"output":"base.%(ext)s","continue":true},"download":{"skip_unavailable_fragments":true,"abort_on_unavailable_fragments":true}}`),
		[]byte(`{"filesystem":{"output":"over.%(ext)s"}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Filesystem.Output == nil || *cfg.Filesystem.Output != "over.%(ext)s" {
		t.Fatalf("output = %v", cfg.Filesystem.Output)
	}
	if cfg.Filesystem.Continue == nil || !*cfg.Filesystem.Continue {
		t.Fatal("base continue was dropped")
	}
	if err = cfg.Validate(); err != nil {
		t.Fatalf("merged config invalid: %v", err)
	}
	if len(warnings) == 0 {
		t.Fatal("expected conflict warnings from base")
	}
}

func TestFlagConfig_ValidateUntrusted(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		json      string
		wantPaths []string
	}{
		{name: "empty", json: `{}`},
		{
			name: "safe-flags",
			json: `{"video_format":{"format_sort":["res,ext:mp4:m4a"]},"video_selection":{"no_playlist":true}}`,
		},
		{
			name:      "exec",
			json:      `{"post_processing":{"exec":["touch /tmp/pwned"]}}`,
			wantPaths: []string{"post_processing.exec"},
		},
		{
			name:      "output",
			json:      `{"filesystem":{"output":"/etc/%(title)s"}}`,
			wantPaths: []string{"filesystem.output"},
		},
		{
			name:      "bool-true",
			json:      `{"network":{"enable_file_urls":true}}`,
			wantPaths: []string{"network.enable_file_urls"},
		},
		{
			name: "bool-false",
			json: `{"workarounds":{"no_check_certificates":false}}`,
		},
		{
			name: "multiple",
			json: `{"general":{"config_locations":["/tmp/evil.conf"]},"network":{"proxy":"http://127.0.0.1:8080"}}`,
			wantPaths: []string{
				"general.config_locations",
				"network.proxy",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var fc FlagConfig
			if err := json.Unmarshal([]byte(tt.json), &fc); err != nil {
				t.Fatal(err)
			}

			if err := fc.Validate(); err != nil {
				t.Fatalf("expected config to pass regular validation: %v", err)
			}

			err := fc.ValidateUntrusted()
			if len(tt.wantPaths) == 0 {
				if err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
				return
			}

			if !errors.Is(err, ErrUnsafeFlag) {
				t.Fatalf("expected error to wrap ErrUnsafeFlag, got: %v", err)
			}

			var paths []string
			for _, e := range JSONParsingFlagErrors(err) {
				paths = append(paths, e.JSONPath)
			}
			slices.Sort(paths)

			if !slices.Equal(paths, tt.wantPaths) {
				t.Fatalf("expected unsafe paths %q, got %q", tt.wantPaths, paths)
			}
		})
	}
}

func TestFlagConfig_ValidateUntrusted_invalid(t *testing.T) {
	t.Parallel()

	fc := &FlagConfig{}
	fc.General.IgnoreErrors = new(true)
	fc.General.AbortOnError = new(true)

	if err := fc.ValidateUntrusted(); err == nil || errors.Is(err, ErrUnsafeFlag) {
		t.Fatalf("expected regular validation error, got: %v", err)
	}
}

// TestFlagConfig_ValidateUntrusted_allUnsafe sets every [FlagConfig] field whose
// option is marked as unsafe in optiondata, and ensures each one is rejected.
// The generated check differs by field type, so this covers all of them.
func TestFlagConfig_ValidateUntrusted_allUnsafe(t *testing.T) {
	t.Parallel()

	unsafe := map[string]string{} // flag -> reason.
	for _, opt := range optiondata.Options {
		if opt.Unsafe != "" && !opt.Executable {
			unsafe[opt.DefaultFlag] = opt.Unsafe
		}
	}
	if len(unsafe) == 0 {
		t.Fatal("expected at least one unsafe option in optiondata")
	}

	found := map[string]bool{}

	cfg := reflect.ValueOf(&FlagConfig{}).Elem()
	for i := range cfg.NumField() {
		group := cfg.Field(i)
		groupName, _, _ := strings.Cut(cfg.Type().Field(i).Tag.Get("json"), ",")

		for j := range group.NumField() {
			field := group.Type().Field(j)
			name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			opt := optiondata.FindByName(name)
			if opt == nil || opt.Unsafe == "" || opt.Executable {
				continue
			}
			found[opt.DefaultFlag] = true

			t.Run(opt.DefaultFlag, func(t *testing.T) {
				t.Parallel()

				fc := &FlagConfig{}
				setNonZero(t, reflect.ValueOf(fc).Elem().Field(i).Field(j))

				errs := JSONParsingFlagErrors(fc.ValidateUntrusted())
				if len(errs) != 1 {
					t.Fatalf("expected exactly one error, got %d: %v", len(errs), errs)
				}

				if want := groupName + "." + name; errs[0].JSONPath != want {
					t.Fatalf("expected json path %q, got %q", want, errs[0].JSONPath)
				}
				if errs[0].Flag != opt.DefaultFlag {
					t.Fatalf("expected flag %q, got %q", opt.DefaultFlag, errs[0].Flag)
				}
				if !errors.Is(errs[0], ErrUnsafeFlag) || !strings.Contains(errs[0].Error(), opt.Unsafe) {
					t.Fatalf("expected error to wrap ErrUnsafeFlag with reason %q, got: %v", opt.Unsafe, errs[0])
				}
			})
		}
	}

	for flag := range unsafe {
		if !found[flag] {
			t.Errorf("unsafe option %s not found in FlagConfig", flag)
		}
	}
}

// setNonZero sets v (a pointer or slice field) to a value which results in the
// flag being set.
func setNonZero(t *testing.T, v reflect.Value) {
	t.Helper()

	switch v.Kind() { //nolint:exhaustive
	case reflect.Pointer:
		elem := reflect.New(v.Type().Elem())
		switch elem.Elem().Kind() { //nolint:exhaustive
		case reflect.Bool:
			elem.Elem().SetBool(true)
		case reflect.String:
			elem.Elem().SetString("x")
		}
		v.Set(elem)
	case reflect.Slice:
		s := reflect.MakeSlice(v.Type(), 1, 1)
		if s.Index(0).Kind() == reflect.Pointer {
			setNonZero(t, s.Index(0))
		}
		v.Set(s)
	case reflect.Struct, reflect.String, reflect.Bool:
		// Element of a slice, or the target of a pointer: zero values are fine.
	default:
		t.Fatalf("unsupported field kind: %s", v.Kind())
	}
}
