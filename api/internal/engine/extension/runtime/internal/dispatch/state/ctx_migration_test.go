package state

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"
)

type migrationSpy struct{ calls []string }

func (spy *migrationSpy) Handoff(
	context.Context,
) (
	result witabi.Result[[]witabi.Tuple2[string, []uint8], wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Handoff")
	return result, nil
}

func TestCtxMigrationForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Handoff", call: func(ctx context.Context) error {
			_, err := ctxMigration{resolve: scope.From}.Handoff(ctx)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &migrationSpy{}
			ctx := scope.With(context.Background(), wit.Imports{Migration: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
