package system

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/stretchr/testify/require"
)

type processSpy struct{ calls []string }

func (spy *processSpy) Run(
	context.Context,
	wit.ProcessCommand,
) (
	result wit.Result[wit.ProcessChild, wit.Error],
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
			_, err := ctxProcess{resolve: scope.From}.Run(ctx, *new(wit.ProcessCommand))
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &processSpy{}
			ctx := scope.With(context.Background(), wit.Imports{Process: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
