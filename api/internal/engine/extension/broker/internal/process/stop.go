package process

import (
	"errors"
	"log/slog"
	"syscall"
	"time"
)

func (r *Runner) terminate(
	group int,
	exited <-chan struct{},
) {
	r.signal(group, syscall.SIGTERM)
	timer := time.NewTimer(r.limits.Grace)
	defer timer.Stop()
	select {
	case <-exited:
	case <-timer.C:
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
