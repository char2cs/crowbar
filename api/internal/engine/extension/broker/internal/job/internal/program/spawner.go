package program

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"syscall"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/identity"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
)

const noCode = -1

type spawner struct {
	records orphan.Store
	timer   clock.Source
	grace   time.Duration
}

func (s *spawner) Run(
	ctx context.Context,
	command *exec.Cmd,
	streams Streams,
) (
	exit Exit,
	err error,
) {
	if closed(ctx.Done()) {
		return Exit{Code: noCode, Stopped: true}, nil
	}
	started, err := s.start(command, streams)
	if err != nil {
		return Exit{Code: noCode}, err
	}
	streams.Started()
	return started.follow(ctx)
}

func (s *spawner) start(
	command *exec.Cmd,
	streams Streams,
) (
	started *running,
	err error,
) {
	opened, err := openPipes()
	if err != nil {
		return nil, err
	}
	command.Stdin, command.Stdout, command.Stderr = opened.input[0], opened.output[1], opened.log[1]
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err = command.Start(); err != nil {
		return nil, errors.Join(fmt.Errorf("job: start %s: %w", command.Path, err), opened.close())
	}
	started = &running{spawner: s, cmd: command, pipes: opened}
	if err = started.watch(streams); err != nil {
		return nil, errors.Join(err, started.kill(), started.end())
	}
	return started, nil
}

func (s *spawner) identify(
	pid int,
) (
	leader identity.Process,
	err error,
) {
	leader, alive, err := identity.Capture(pid)
	if err != nil || alive {
		return leader, err
	}
	boot, err := identity.BootID()
	return identity.Process{Group: pid, Boot: boot}, err
}
