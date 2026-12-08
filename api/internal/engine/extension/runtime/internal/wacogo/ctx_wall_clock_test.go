package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type wallClockSpy struct{ calls []string }

func (spy *wallClockSpy) Now(
	context.Context,
) (
	result WallClockDatetime,
	err error,
) {
	spy.calls = append(spy.calls, "Now")
	return result, nil
}

func (spy *wallClockSpy) Resolution(
	context.Context,
) (
	result WallClockDatetime,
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
			_, err := ctxWallClock{resolve: importsFrom}.Now(ctx)
			return err
		}},
		{name: "Resolution", call: func(ctx context.Context) error {
			_, err := ctxWallClock{resolve: importsFrom}.Resolution(ctx)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &wallClockSpy{}
			ctx := WithImports(context.Background(), Imports{WallClock: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
