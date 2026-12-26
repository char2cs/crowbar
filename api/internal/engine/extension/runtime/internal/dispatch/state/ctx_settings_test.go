package state

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/stretchr/testify/require"
)

type settingsSpy struct{ calls []string }

func (spy *settingsSpy) Get(
	context.Context,
	string,
) (
	result *string,
	err error,
) {
	spy.calls = append(spy.calls, "Get")
	return result, nil
}

func TestCtxSettingsForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Get", call: func(ctx context.Context) error {
			_, err := ctxSettings{resolve: scope.From}.Get(ctx, "")
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &settingsSpy{}
			ctx := scope.With(context.Background(), wit.Imports{Settings: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
