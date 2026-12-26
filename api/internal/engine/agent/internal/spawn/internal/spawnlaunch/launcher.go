package spawnlaunch

import (
	"context"
	"errors"
	"fmt"
	osexec "os/exec"

	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/procenv"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/process"
)

var ErrEmptyCommand = errors.New("agents: launch needs a command")

func NewLauncher() process.Launcher {
	return launcherFunc(launch)
}

func launch(
	ctx context.Context,
	argv []string,
	env []string,
	dir string,
) (
	process.Handle,
	error,
) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(argv) == 0 {
		return nil, ErrEmptyCommand
	}
	executable := procenv.ResolveExecutable(argv[0], env, binpath.Resolve)
	cmd := &osexec.Cmd{
		Path: executable,
		Args: append([]string{executable}, argv[1:]...),
		Dir:  dir,
		Env:  append([]string(nil), env...),
	}
	procenv.IsolateProcessGroup(cmd)
	return startProcess(cmd)
}

func startProcess(
	cmd *osexec.Cmd,
) (
	process.Handle,
	error,
) {
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("agents: launch stdin: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("agents: launch stdout: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("agents: launch start: %w", err)
	}
	return &directProcess{cmd: cmd, stdin: stdin, stdout: stdout}, nil
}
