package orphan

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"syscall"
	"time"
)

type Sweeper struct {
	store *Store
	grace time.Duration
	log   *slog.Logger
}

func NewSweeper(
	dir string,
	grace time.Duration,
	log *slog.Logger,
) (
	sweeper *Sweeper,
	err error,
) {
	store, err := NewStore(dir)
	if err != nil {
		return nil, err
	}
	return &Sweeper{store: store, grace: grace, log: log}, nil
}

func (s *Sweeper) Sweep(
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

func (s *Sweeper) terminate(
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

func (s *Sweeper) wait(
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

func (s *Sweeper) kill(
	targets []record,
) {
	for _, rec := range targets {
		if !rec.replaced() {
			s.signal(rec, syscall.SIGKILL)
		}
		s.forget(rec)
	}
}

func (s *Sweeper) forget(
	rec record,
) {
	err := s.store.Remove(rec.Group)
	if err != nil {
		s.log.Warn("process: sweep record", slog.Any("err", err))
	}
}

func (s *Sweeper) signal(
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
