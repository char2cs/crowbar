package env

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witwallclock "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/wallclock"

	"github.com/stretchr/testify/require"
)

type wallClockSpy struct{ calls []string }

func (spy *wallClockSpy) Now(
	context.Context,
) (
	result witwallclock.Datetime,
	err error,
) {
	spy.calls = append(spy.calls, "Now")
	return result, nil
}

func (spy *wallClockSpy) Resolution(
	context.Context,
) (
	result witwallclock.Datetime,
	err error,
) {
	spy.calls = append(spy.calls, "Resolution")
	return result, nil
}

func TestCtxWallClockForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Now", call: func(ctx context.Context) error {
			_, err := ctxWallClock{resolve: scope.From}.Now(ctx)
			return err
		}},
		{name: "Resolution", call: func(ctx context.Context) error {
			_, err := ctxWallClock{resolve: scope.From}.Resolution(ctx)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &wallClockSpy{}
			ctx := scope.With(context.Background(), wit.Imports{WallClock: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
