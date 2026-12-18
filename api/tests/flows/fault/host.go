package fault

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"syscall"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"
)

var ErrNotBooted = errors.New("fault: the engine has not been booted")

type Host struct {
	spec    engine.Spec
	start   StartFunc
	current Engine
}

func NewHost(
	spec engine.Spec,
	start StartFunc,
) *Host {
	return &Host{spec: spec, start: start}
}

func (h *Host) Boot(
	ctx context.Context,
) error {
	started, err := h.start(ctx, h.spec)
	if err != nil {
		return fmt.Errorf("boot engine: %w", err)
	}
	if err = started.WaitHealthy(ctx); err != nil {
		return errors.Join(fmt.Errorf("boot engine: %w", err), started.Stop(ctx))
	}
	h.current = started
	return nil
}

func (h *Host) Reboot(
	ctx context.Context,
) error {
	if h.current != nil {
		if err := expectKilled(h.current.Stop(ctx)); err != nil {
			return fmt.Errorf("reboot engine: %w", err)
		}
		h.current = nil
	}
	return h.Boot(ctx)
}

func (h *Host) Stop(
	ctx context.Context,
) error {
	current, err := h.Current()
	if err != nil {
		return fmt.Errorf("stop engine: %w", err)
	}
	return expectKilled(current.Stop(ctx))
}

func (h *Host) Current() (
	current Engine,
	err error,
) {
	if h.current == nil {
		return nil, ErrNotBooted
	}
	return h.current, nil
}

func expectKilled(
	err error,
) error {
	var exit *exec.ExitError
	if !errors.As(err, &exit) || stopWentWrong(err) {
		return err
	}
	status, waited := exit.Sys().(syscall.WaitStatus)
	diedBySigkill := waited && status.Signal() == syscall.SIGKILL
	if diedBySigkill {
		return nil
	}
	return err
}

func stopWentWrong(
	err error,
) bool {
	var leftover *reap.LeftoverError
	return errors.As(err, &leftover)
}
