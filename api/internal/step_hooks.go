package internal

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/hooklistener"
)

func openHooks(
	ctx context.Context,
	e env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	in.hooks, err = hooklistener.Listen(ctx, e.gate, hookPublisher{home: e.home.Root()})
	if err != nil {
		return layers{}, nil, fmt.Errorf("listen: %w", err)
	}
	hooks := in.hooks
	return in, func(context.Context) error { return hooks.Close() }, nil
}
