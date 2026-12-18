package env

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/stretchr/testify/require"
)

type logSpy struct{ calls []string }

func (spy *logSpy) Write(
	context.Context,
	wit.LogLevel,
	string,
) (
	err error,
) {
	spy.calls = append(spy.calls, "Write")
	return nil
}

func (spy *logSpy) Status(
	context.Context,
	[]wit.Tuple2[wit.Tone, string],
) (
	err error,
) {
	spy.calls = append(spy.calls, "Status")
	return nil
}

func TestCtxLogForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Write", call: func(ctx context.Context) error {
			return ctxLog{resolve: scope.From}.Write(ctx, *new(wit.LogLevel), "")
		}},
		{name: "Status", call: func(ctx context.Context) error {
			return ctxLog{resolve: scope.From}.Status(ctx, nil)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &logSpy{}
			ctx := scope.With(context.Background(), wit.Imports{Log: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
