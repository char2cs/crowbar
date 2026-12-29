package env

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witlog "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/log"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"
)

type logSpy struct{ calls []string }

func (spy *logSpy) Write(
	context.Context,
	witlog.Level,
	string,
) (
	err error,
) {
	spy.calls = append(spy.calls, "Write")
	return nil
}

func (spy *logSpy) Status(
	context.Context,
	[]witabi.Tuple2[wittypes.Tone, string],
) (
	err error,
) {
	spy.calls = append(spy.calls, "Status")
	return nil
}

func (spy *logSpy) Facts(
	context.Context,
	string,
	[]witlog.Fact,
) (
	err error,
) {
	spy.calls = append(spy.calls, "Facts")
	return nil
}

func TestCtxLogForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Write", call: func(ctx context.Context) error {
			return ctxLog{resolve: scope.From}.Write(ctx, *new(witlog.Level), "")
		}},
		{name: "Status", call: func(ctx context.Context) error {
			return ctxLog{resolve: scope.From}.Status(ctx, nil)
		}},
		{name: "Facts", call: func(ctx context.Context) error {
			return ctxLog{resolve: scope.From}.Facts(ctx, "", nil)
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
