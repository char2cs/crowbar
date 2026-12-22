package containment

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment/internal/supervisor"
)

type Containment struct {
	Runner supervisor.Runner
	Status supervisor.Status
}

type endingKey struct{}

type ending func(cause error) error

func WithEnding(
	ctx context.Context,
	ended func(cause error) error,
) context.Context {
	return context.WithValue(ctx, endingKey{}, ending(ended))
}

func end(
	ctx context.Context,
	cause error,
) error {
	ended, found := ctx.Value(endingKey{}).(ending)
	if !found {
		return nil
	}
	return ended(cause)
}
