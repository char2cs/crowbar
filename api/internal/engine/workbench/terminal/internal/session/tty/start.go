package tty

import (
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"slices"

	"github.com/creack/pty"
)

const minDimension = 1

func Command(
	name string,
	args []string,
	dir string,
	env []string,
) (
	*exec.Cmd,
	error,
) {
	path, err := exec.LookPath(name)
	if err != nil {
		return nil, fmt.Errorf("tty: lookup %s: %w", name, err)
	}
	return &exec.Cmd{Path: path, Args: slices.Concat([]string{name}, args), Dir: dir, Env: env}, nil
}

func Start(
	cmd *exec.Cmd,
	cols int,
	rows int,
) (
	*os.File,
	error,
) {
	blocking, err := pty.Start(cmd)
	if err != nil {
		return nil, fmt.Errorf("tty: pty start: %w", err)
	}
	ptmx, err := pollable(blocking)
	if err != nil {
		return nil, abort(cmd, err)
	}
	if err := Resize(ptmx, Dimension(cols), Dimension(rows)); err != nil {
		Close(ptmx)
		return nil, abort(cmd, err)
	}
	return ptmx, nil
}

func Dimension(
	n int,
) uint16 {
	if n < minDimension {
		return minDimension
	}
	if n > math.MaxUint16 {
		return math.MaxUint16
	}
	return uint16(n)
}

func abort(
	cmd *exec.Cmd,
	cause error,
) error {
	killErr := Kill(cmd.Process)
	if killErr == nil {
		Reap(cmd)
	}
	return errors.Join(fmt.Errorf("tty: size pty: %w", cause), killErr)
}
