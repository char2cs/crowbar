package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
)

var ErrClosed = errors.New("server: closed")

var ErrNoSpawn = errors.New("server: no spawn closure")

var ErrReplaced = errors.New("server: transport replaced")

func New(
	ctx context.Context,
	command string,
	args []string,
	dir string,
	initOptions map[string]any,
) (
	*Session,
	error,
) {
	s := newSession(initOptions)
	s.spawn = commandSpawn(command, args, dir, s.handleProcessExit)
	transport, err := s.spawn(ctx)
	if err != nil {
		return nil, err
	}
	s.swapTransport(transport)
	return s, nil
}

func commandSpawn(
	command string,
	args []string,
	dir string,
	onExit func(),
) spawnFunc {
	return func(
		_ context.Context,
	) (
		io.ReadWriteCloser,
		error,
	) {
		path, err := exec.LookPath(command)
		if err != nil {
			return nil, fmt.Errorf("process: lookup %s: %w", command, err)
		}
		cmd := &exec.Cmd{
			Path: path,
			Args: slices.Concat([]string{command}, args),
			Dir:  dir,
		}
		return newProcessTransport(cmd, onExit)
	}
}
