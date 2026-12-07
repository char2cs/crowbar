package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type migrationSpy struct{ calls []string }

func (spy *migrationSpy) Handoff(
	context.Context,
) (
	result Result[[]Tuple2[string, []uint8], Error],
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
			_, err := ctxMigration{resolve: importsFrom}.Handoff(ctx)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &migrationSpy{}
			ctx := WithImports(context.Background(), Imports{Migration: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
