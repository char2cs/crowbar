package orphan

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"syscall"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan/internal/identity"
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
	boot, err := identity.BootID()
	if err != nil {
		return errors.Join(loadErr, err)
	}
	targets := s.terminate(records, boot)
	waitErr := s.wait(ctx, targets)
	s.kill(targets)
	return errors.Join(loadErr, waitErr)
}

func (s *reaper) terminate(
	records []identity.Process,
	boot string,
) (
	targets []identity.Process,
) {
	for _, rec := range records {
		if !rec.Owned(boot) {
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
	targets []identity.Process,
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
		return fmt.Errorf("orphan: sweep: %w", ctx.Err())
	}
}

func (s *reaper) kill(
	targets []identity.Process,
) {
	for _, rec := range targets {
		if !rec.Replaced() {
			s.signal(rec, syscall.SIGKILL)
		}
		s.forget(rec)
	}
}

func (s *reaper) forget(
	rec identity.Process,
) {
	err := s.store.Remove(rec.Group)
	if err != nil {
		s.log.Warn("orphan: sweep record", slog.Any("err", err))
	}
}

func (s *reaper) signal(
	rec identity.Process,
	signal syscall.Signal,
) {
	err := signalGroup(rec.Group, signal)
	if err != nil {
		s.log.Warn("orphan: sweep signal", slog.Int("group", rec.Group), slog.String("signal", signal.String()), slog.Any("err", err))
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
		return fmt.Errorf("orphan: signal group %d: %w", group, err)
	}
	return nil
}

func NewSweeper(
	dir string,
	grace time.Duration,
	log *slog.Logger,
) (
	sweeper Sweeper,
	err error,
) {
	store, err := openRecords(dir)
	if err != nil {
		return nil, err
	}
	return &reaper{store: store, grace: grace, log: log}, nil
}
