package hermesfake

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

var ErrActionType = errors.New("hermes: step carries an unexpected action")

type stepFunc func(ctx context.Context, t *turn, action script.Action) error

func typed[A script.Action](
	do func(t *turn, ctx context.Context, action A) error,
) stepFunc {
	return func(
		ctx context.Context,
		t *turn,
		action script.Action,
	) error {
		asserted, matches := action.(A)
		if !matches {
			return fmt.Errorf("run step: %T: %w", action, ErrActionType)
		}
		return do(t, ctx, asserted)
	}
}

func bare(
	do func(t *turn, ctx context.Context) error,
) stepFunc {
	return func(
		ctx context.Context,
		t *turn,
		_ script.Action,
	) error {
		return do(t, ctx)
	}
}
