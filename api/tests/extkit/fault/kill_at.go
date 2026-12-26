package fault

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/client"
)

func KillAt(
	ctx context.Context,
	s *session.Session,
	fact string,
	trigger func(context.Context) error,
) (
	killed bool,
	err error,
) {
	if err = arm(ctx, s, fact); err != nil {
		return false, err
	}
	triggerErr := trigger(ctx)
	settleErr := settle(ctx, s)
	if settleErr == nil {
		return unkilled(ctx, s, fact)
	}
	var refused *client.CallError
	if errors.As(settleErr, &refused) {
		return false, errors.Join(settleErr, triggerErr)
	}
	if err = bootAfterKill(ctx, s, fact, triggerErr); err != nil {
		return false, err
	}
	return true, nil
}

func unkilled(
	ctx context.Context,
	s *session.Session,
	fact string,
) (
	killed bool,
	err error,
) {
	disarmErr := disarm(ctx, s)
	if disarmErr == nil {
		return false, s.Restart(ctx)
	}
	if err = bootAfterKill(ctx, s, fact, disarmErr); err != nil {
		return false, err
	}
	return true, nil
}
