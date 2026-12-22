package process

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"syscall"
)

func NewCommand(
	argv []string,
	env []string,
	dir string,
) (
	*exec.Cmd,
	error,
) {
	path, err := exec.LookPath(argv[0])
	if err != nil {
		return nil, fmt.Errorf("conform: find %s: %w", argv[0], err)
	}
	return &exec.Cmd{Path: path, Args: argv, Env: env, Dir: dir}, nil
}

func OwnGroup() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setpgid: true}
}

func KillOnDone(
	ctx context.Context,
	command *exec.Cmd,
) (release func() bool) {
	return context.AfterFunc(ctx, func() {
		if err := KillGroup(command); err != nil {
			slog.Warn("conform: stop the CLI", "err", err)
		}
	})
}
