package process

import (
	"errors"
	"log/slog"
	"syscall"
)

func (r *Runner) terminate(
	group int,
	exited <-chan struct{},
) {
	r.signal(group, syscall.SIGTERM)
	grace := r.clock.After(r.limits.Grace)
	select {
	case <-exited:
	case <-grace:
		r.signal(group, syscall.SIGKILL)
	}
}

func (r *Runner) signal(
	group int,
	signal syscall.Signal,
) {
	err := syscall.Kill(-group, signal)
	if err != nil && !errors.Is(err, syscall.ESRCH) {
		r.log.Warn("process: signal group", slog.Int("group", group), slog.String("signal", signal.String()), slog.Any("err", err))
	}
}
