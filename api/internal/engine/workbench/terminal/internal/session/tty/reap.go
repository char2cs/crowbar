package tty

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"syscall"
)

func Reap(
	cmd *exec.Cmd,
) int {
	if cmd == nil {
		return -1
	}
	err := cmd.Wait()
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return -1
}

func IsNormalClose(
	err error,
) bool {
	if errors.Is(err, io.EOF) || errors.Is(err, os.ErrClosed) {
		return true
	}
	var errno syscall.Errno
	return errors.As(err, &errno) && errno == syscall.EIO
}
