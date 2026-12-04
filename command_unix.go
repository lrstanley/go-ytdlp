// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

//go:build unix

package ytdlp

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// applySyscall applies any OS-specific syscall attributes to the command.
func applySyscall(cmd *exec.Cmd, separateProcessGroup bool) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: separateProcessGroup,
	}

	// By default, exec.CommandContext sends SIGKILL on context cancel. The
	// yt-dlp release binaries are PyInstaller bundles (a bootloader process
	// that runs yt-dlp as a child process), so SIGKILL only stops the
	// bootloader, and yt-dlp (and any ffmpeg it started) keeps running.
	// Send SIGINT instead, which the bootloader forwards and yt-dlp handles
	// by stopping ffmpeg. If it hasn't exited after cmd.WaitDelay (see
	// [Command.SetCancelMaxWait]), os/exec still kills it.
	cmd.Cancel = func() error {
		sig := syscall.SIGINT
		if cmd.WaitDelay <= 0 {
			sig = syscall.SIGKILL
		}
		return signalProcess(cmd, separateProcessGroup, sig)
	}
}

// signalProcess sends sig to the command's process, or to its whole process
// group (yt-dlp and all of its children) if it was started in a separate
// process group, in which case it is the group leader.
func signalProcess(cmd *exec.Cmd, processGroup bool, sig syscall.Signal) error {
	if !processGroup {
		return cmd.Process.Signal(sig)
	}

	err := syscall.Kill(-cmd.Process.Pid, sig)
	if errors.Is(err, syscall.ESRCH) {
		return os.ErrProcessDone
	}
	return err
}

func isExecutable(_ string, stat os.FileInfo) bool {
	// On Unix systems, check if executable bit is set (user, group, or others).
	return stat.Mode().Perm()&0o100 != 0 || stat.Mode().Perm()&0o010 != 0 || stat.Mode().Perm()&0o001 != 0
}
