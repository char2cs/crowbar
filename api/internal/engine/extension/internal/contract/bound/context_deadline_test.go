package bound_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	calldeadline "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget/deadline"
)

func TestWithinCarriesTheDeadlineToTheCall(t *testing.T) {
	tests := []struct {
		name   string
		origin event.Origin
	}{
		{name: "user action", origin: event.UserOrigin()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built := contextFor(tt.origin)

			bounded, cancel := bound.Within(context.Background(), built)
			defer cancel()

			deadline, ok := bounded.Deadline()
			require.True(t, ok)
			require.Equal(t, built.Deadline, deadline)
		})
	}
}

func within(
	ctx context.Context,
) (
	context.Context,
	context.CancelFunc,
) {
	return bound.Within(ctx, contextFor(event.UserOrigin()))
}

func until(
	ctx context.Context,
) (
	context.Context,
	context.CancelFunc,
) {
	return bound.Until(ctx, contextFor(event.UserOrigin()).Deadline)
}

func TestACallBoundHereCarriesItsDeadlineToTheRuntime(t *testing.T) {
	tests := []struct {
		name  string
		bound func(context.Context) (context.Context, context.CancelFunc)
	}{
		{name: "within a built context", bound: within},
		{name: "until a moment", bound: until},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bounded, cancel := tt.bound(t.Context())
			defer cancel()

			carried, found := calldeadline.From(bounded)

			require.True(t, found)
			require.Equal(t, contextFor(event.UserOrigin()).Deadline, carried)
		})
	}
}
