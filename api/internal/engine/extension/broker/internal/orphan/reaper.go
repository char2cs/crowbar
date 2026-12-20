package orphan

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"syscall"
	"time"
)

type reaper struct {
	store *records
	grace time.Duration
	log   *slog.Logger
}

func (s *reaper) Sweep(
	ctx context.Context,
) (
	err error,
) {
	records, loadErr := s.store.load()
	boot, err := bootID()
	if err != nil {
		return errors.Join(loadErr, err)
	}
	targets := s.terminate(records, boot)
	waitErr := s.wait(ctx, targets)
	s.kill(targets)
	return errors.Join(loadErr, waitErr)
}

func (s *reaper) terminate(
	records []record,
	boot string,
) (
	targets []record,
) {
	for _, rec := range records {
		if !rec.owned(boot) {
			s.forget(rec)
			continue
		}
		s.signal(rec, syscall.SIGTERM)
		targets = append(targets, rec)
	}
	return targets
}

func (s *reaper) wait(
	ctx context.Context,
	targets []record,
) (
	err error,
) {
	if len(targets) == 0 {
		return nil
	}
	timer := time.NewTimer(s.grace)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("process: sweep: %w", ctx.Err())
	}
}

func (s *reaper) kill(
	targets []record,
) {
	for _, rec := range targets {
		if !rec.replaced() {
			s.signal(rec, syscall.SIGKILL)
		}
		s.forget(rec)
	}
}

func (s *reaper) forget(
	rec record,
) {
	err := s.store.Remove(rec.Group)
	if err != nil {
		s.log.Warn("process: sweep record", slog.Any("err", err))
	}
}

func (s *reaper) signal(
	rec record,
	signal syscall.Signal,
) {
	err := signalGroup(rec.Group, signal)
	if err != nil {
		s.log.Warn("process: sweep signal", slog.Int("group", rec.Group), slog.String("signal", signal.String()), slog.Any("err", err))
	}
}

func signalGroup(
	group int,
	signal syscall.Signal,
) (
	err error,
) {
	err = syscall.Kill(-group, signal)
	if err != nil && !errors.Is(err, syscall.ESRCH) {
		return fmt.Errorf("process: signal group %d: %w", group, err)
	}
	return nil
}
