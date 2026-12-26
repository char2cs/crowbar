package shell

import (
	"context"
	"errors"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine/await"
	"github.com/char2cs/crowbar/api/tests/flows/engine/provider"
	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"
)

func leavingNothing(
	stop func(ctx context.Context) error,
	tag string,
	wait time.Duration,
) func(ctx context.Context) error {
	return func(
		ctx context.Context,
	) error {
		escaped := provider.VerifyProviders(ctx, tag, provider.FakesDir())
		stopped := stop(ctx)
		return errors.Join(escaped, stopped, outlivedBy(ctx, tag, wait))
	}
}

func abandoned(
	ctx context.Context,
	tag string,
	wait time.Duration,
	cause error,
) error {
	return errors.Join(cause, outlivedBy(context.WithoutCancel(ctx), tag, wait))
}

func outlivedBy(
	ctx context.Context,
	tag string,
	wait time.Duration,
) error {
	members, err := reap.Tagged(ctx, tag)
	if err != nil {
		return err
	}
	outlived := await.Exit(wait, members)
	if outlived == nil {
		return nil
	}
	return errors.Join(outlived, reap.KillTagged(ctx, tag), await.Exit(wait, members))
}
