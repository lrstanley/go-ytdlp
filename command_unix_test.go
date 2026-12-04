// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

//go:build unix

package ytdlp

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// fakeInterruptible writes a fake yt-dlp executable that runs until it is
// interrupted, and creates the marker file when it receives SIGINT.
func fakeInterruptible(t *testing.T) (script, marker string) {
	t.Helper()

	dir := t.TempDir()
	script = filepath.Join(dir, "fake-yt-dlp")
	marker = filepath.Join(dir, "interrupted")

	err := os.WriteFile(script, []byte(`#!/bin/sh
trap 'touch "$MARKER"; exit 130' INT
while :; do sleep 0.1; done
`), 0o700) //nolint:gosec
	if err != nil {
		t.Fatal(err)
	}
	return script, marker
}

func TestCommand_CancelSendsInterrupt(t *testing.T) {
	t.Parallel()

	for _, separateProcessGroup := range []bool{false, true} {
		t.Run(fmt.Sprintf("separateProcessGroup=%v", separateProcessGroup), func(t *testing.T) {
			t.Parallel()

			script, marker := fakeInterruptible(t)

			ctx, cancel := context.WithCancel(context.Background())
			time.AfterFunc(500*time.Millisecond, cancel)

			start := time.Now()
			_, err := New().
				SetExecutable(script).
				SetEnvVar("MARKER", marker).
				SetSeparateProcessGroup(separateProcessGroup).
				SetCancelMaxWait(10*time.Second).
				Run(ctx, "https://example.com")
			if err == nil {
				t.Fatal("expected an error from a canceled command")
			}

			if _, err = os.Stat(marker); err != nil {
				t.Fatalf("expected the process to receive SIGINT: %v", err)
			}

			if d := time.Since(start); d > 5*time.Second {
				t.Fatalf("expected the process to exit on SIGINT, well before the cancel max wait, took %s", d)
			}
		})
	}
}

func TestCommand_CancelZeroMaxWaitKills(t *testing.T) {
	t.Parallel()

	script, marker := fakeInterruptible(t)

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(500*time.Millisecond, cancel)

	_, err := New().
		SetExecutable(script).
		SetEnvVar("MARKER", marker).
		SetSeparateProcessGroup(true).
		SetCancelMaxWait(0).
		Run(ctx, "https://example.com")
	if err == nil {
		t.Fatal("expected an error from a canceled command")
	}

	if _, err = os.Stat(marker); err == nil {
		t.Fatal("expected the process to be killed without SIGINT when the cancel max wait is zero")
	}
}

// TestCommand_CancelKillsProcessGroup checks that, with a separate process
// group, a child that ignores SIGINT and doesn't hold yt-dlp's output open
// (like ffmpeg writing to a file) is killed when the run returns, even though
// os/exec only kills the group leader.
func TestCommand_CancelKillsProcessGroup(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	script := filepath.Join(dir, "fake-yt-dlp")
	pidFile := filepath.Join(dir, "child.pid")

	err := os.WriteFile(script, []byte(`#!/bin/sh
trap '' INT
sh -c 'trap "" INT; echo $$ > "$CHILD_PID"; exec sleep 60' </dev/null >/dev/null 2>&1 &
while :; do sleep 0.1; done
`), 0o700) //nolint:gosec
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(500*time.Millisecond, cancel)

	start := time.Now()
	_, err = New().
		SetExecutable(script).
		SetEnvVar("CHILD_PID", pidFile).
		SetSeparateProcessGroup(true).
		SetCancelMaxWait(500*time.Millisecond).
		Run(ctx, "https://example.com")
	if err == nil {
		t.Fatal("expected an error from a canceled command")
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("expected the process to be killed after the cancel max wait, took %s", d)
	}

	b, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("child never started: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		t.Fatal(err)
	}
	// The killed child is reparented and reaped by init (or a subreaper), so
	// give that a moment.
	deadline := time.Now().Add(5 * time.Second)
	for syscall.Kill(pid, 0) == nil {
		if time.Now().After(deadline) {
			_ = syscall.Kill(pid, syscall.SIGKILL)
			t.Fatalf("expected child process %d to be killed with the process group", pid)
		}
		time.Sleep(50 * time.Millisecond)
	}
}
