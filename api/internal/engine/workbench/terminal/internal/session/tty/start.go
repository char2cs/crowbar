package tty

import (
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"slices"
	"syscall"

	"github.com/charmbracelet/x/term"
	"github.com/creack/pty"
	"golang.org/x/sys/unix"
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
	blocking, err := startUTF8(cmd)
	if err != nil {
		return nil, err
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

func startUTF8(
	cmd *exec.Cmd,
) (
	*os.File,
	error,
) {
	ptmx, terminal, err := pty.Open()
	if err != nil {
		return nil, fmt.Errorf("tty: pty open: %w", err)
	}
	defer Close(terminal)
	if err := carryUTF8(terminal); err != nil {
		Close(ptmx)
		return nil, err
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = terminal, terminal, terminal
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := cmd.Start(); err != nil {
		Close(ptmx)
		return nil, fmt.Errorf("tty: pty start: %w", err)
	}
	return ptmx, nil
}

func carryUTF8(
	terminal *os.File,
) error {
	state, err := term.GetState(terminal.Fd())
	if err != nil {
		return fmt.Errorf("tty: read terminal state: %w", err)
	}
	state.Iflag |= unix.IUTF8
	if err := term.SetState(terminal.Fd(), state); err != nil {
		return fmt.Errorf("tty: set terminal state: %w", err)
	}
	return nil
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
