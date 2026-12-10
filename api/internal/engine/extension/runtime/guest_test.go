package runtime_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func liveInstance(
	ctx context.Context,
	t *testing.T,
) (
	instance runtime.Instance,
) {
	t.Helper()
	engine := benchRuntime(ctx, t, t.TempDir())
	module, err := engine.Compile(ctx, benchWasm(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, module.Close(ctx)) })
	instance, err = engine.Instantiate(ctx, module, benchHost())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, instance.Close(ctx)) })
	return instance
}

func TestGuestCall(t *testing.T) {
	cases := []struct {
		name   string
		export string
		args   []any
		err    error
	}{
		{name: "deactivate", export: "deactivate"},
		{name: "unknown export", export: "nope", err: runtime.ErrUnknownExport},
		{name: "unexpected argument", export: "deactivate", args: []any{1}, err: runtime.ErrArgument},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			_, err := liveInstance(ctx, t).Call(ctx, tc.export, tc.args...)
			require.ErrorIs(t, err, tc.err)
		})
	}
}

func TestGuestUsage(t *testing.T) {
	ctx := context.Background()
	instance := liveInstance(ctx, t)

	usage := instance.Usage()

	require.False(t, usage.Held)
	require.Positive(t, usage.Memory)
}
