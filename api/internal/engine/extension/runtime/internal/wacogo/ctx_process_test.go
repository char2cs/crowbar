package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type processSpy struct{ calls []string }

func (spy *processSpy) Run(
	context.Context,
	ProcessCommand,
) (
	result Result[ProcessChild, Error],
	err error,
) {
	spy.calls = append(spy.calls, "Run")
	return result, nil
}

func TestCtxProcessForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Run", call: func(ctx context.Context) error {
			_, err := ctxProcess{resolve: importsFrom}.Run(ctx, *new(ProcessCommand))
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &processSpy{}
			ctx := WithImports(context.Background(), Imports{Process: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
