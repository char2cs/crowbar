package orphan

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"syscall"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/family"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/identity"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
)

type familyReaper struct {
	store *records
	grace time.Duration
	timer clock.Source
	log   *slog.Logger
}

func NewFamilySweeper(
	dir string,
	grace time.Duration,
	timer clock.Source,
	log *slog.Logger,
) (
	sweeper Sweeper,
	err error,
) {
	store, err := openRecords(dir)
	if err != nil {
		return nil, err
	}
	return &familyReaper{store: store, grace: grace, timer: timer, log: log}, nil
}

func (s *familyReaper) Sweep(
	ctx context.Context,
) (
	err error,
) {
	leaders, loadErr := s.store.load()
	members, err := membersOf(leaders)
	err = errors.Join(loadErr, err, family.Signal(members, syscall.SIGTERM))
	err = errors.Join(err, s.wait(ctx, members))
	for _, leader := range leaders {
		err = errors.Join(err, s.finish(leader))
	}
	return err
}

func (s *familyReaper) wait(
	ctx context.Context,
	members []identity.Process,
) (
	err error,
) {
	if len(members) == 0 {
		return nil
	}
	stop := make(chan struct{})
	gone := make(chan struct{})
	awaited := make(chan error, 1)
	go func() {
		awaited <- family.Await(members, stop)
		close(gone)
	}()
	select {
	case <-gone:
	case <-s.timer.After(s.grace):
	case <-ctx.Done():
		err = fmt.Errorf("orphan: sweep: %w", ctx.Err())
	}
	close(stop)
	<-gone
	return errors.Join(err, <-awaited)
}

func (s *familyReaper) finish(
	leader identity.Process,
) (
	err error,
) {
	for range 2 {
		members, listed := family.Members(leader)
		err = errors.Join(err, listed, family.Signal(members, syscall.SIGKILL))
	}
	if removed := s.store.Remove(leader.Group); removed != nil {
		s.log.Warn("orphan: sweep record", slog.Any("err", removed))
	}
	return err
}

func membersOf(
	leaders []identity.Process,
) (
	members []identity.Process,
	err error,
) {
	for _, leader := range leaders {
		found, listed := family.Members(leader)
		members = append(members, found...)
		err = errors.Join(err, listed)
	}
	return members, err
}
