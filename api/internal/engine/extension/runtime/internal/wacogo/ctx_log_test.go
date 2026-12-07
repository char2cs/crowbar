package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type logSpy struct{ calls []string }

func (spy *logSpy) Write(
	context.Context,
	LogLevel,
	string,
) (
	err error,
) {
	spy.calls = append(spy.calls, "Write")
	return nil
}

func (spy *logSpy) Status(
	context.Context,
	[]Tuple2[Tone, string],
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
			return ctxLog{resolve: importsFrom}.Write(ctx, *new(LogLevel), "")
		}},
		{name: "Status", call: func(ctx context.Context) error {
			return ctxLog{resolve: importsFrom}.Status(ctx, nil)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &logSpy{}
			ctx := WithImports(context.Background(), Imports{Log: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
