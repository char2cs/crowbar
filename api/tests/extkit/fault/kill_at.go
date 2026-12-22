package fault

import (
	"context"
	"errors"
	"time"

	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/engine"
)

const killGrace = time.Second

func KillAt(
	ctx context.Context,
	s *session.Session,
	fact string,
	trigger func(context.Context) error,
) (
	killed bool,
	err error,
) {
	armed, cancel := context.WithCancel(ctx)
	defer cancel()
	err = At(armed, s, fact, untilKilled(s, cancel, trigger))
	if err == nil {
		return true, nil
	}
	if !errors.Is(err, context.Canceled) || ctx.Err() != nil {
		return false, err
	}
	return unkilled(ctx, s)
}

func unkilled(
	ctx context.Context,
	s *session.Session,
) (
	killed bool,
	err error,
) {
	disarmErr := disarm(ctx, s)
	if disarmErr == nil {
		return false, s.Restart(ctx)
	}
	select {
	case <-s.Engine().Exited():
	case <-ctx.Done():
		return false, errors.Join(disarmErr, ctx.Err())
	}
	if s.Engine().ExitCode() != engine.KillExitCode {
		return false, disarmErr
	}
	s.Client().Close()
	return true, s.Boot(ctx)
}

func untilKilled(
	s *session.Session,
	cancel context.CancelFunc,
	trigger func(context.Context) error,
) func(context.Context) error {
	return func(ctx context.Context) error {
		err := trigger(ctx)
		grace := time.NewTimer(killGrace)
		defer grace.Stop()
		select {
		case <-s.Engine().Exited():
		case <-grace.C:
			cancel()
		case <-ctx.Done():
		}
		return err
	}
}
