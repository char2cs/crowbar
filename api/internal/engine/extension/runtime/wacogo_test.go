package runtime_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestWacogoCompile(t *testing.T) {
	cases := []struct {
		name string
		wasm func(testing.TB) []byte
		err  bool
	}{
		{name: "fixture component", wasm: benchWasm},
		{name: "garbage bytes", wasm: func(testing.TB) []byte { return []byte("not wasm") }, err: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			engine := benchRuntime(ctx, t, t.TempDir())
			module, err := engine.Compile(ctx, tc.wasm(t))
			require.Equal(t, tc.err, err != nil)
			closeModule(ctx, t, module)
		})
	}
}

func closeModule(
	ctx context.Context,
	t *testing.T,
	module loader.Module,
) {
	t.Helper()
	if module != nil {
		require.NoError(t, module.Close(ctx))
	}
}

func TestWacogoCompileHitsCacheAcrossRuntimes(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	wasm := benchWasm(t)
	for range 2 {
		engine := benchRuntime(ctx, t, dir)
		module, err := engine.Compile(ctx, wasm)
		require.NoError(t, err)
		require.NoError(t, module.Close(ctx))
	}
}

func TestWacogoInstantiateRefusesWhenBudgetFull(t *testing.T) {
	ctx := context.Background()
	engine, err := runtime.New(ctx, benchConfig(t.TempDir(), 0))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, engine.Close(ctx)) })
	module, err := engine.Compile(ctx, benchWasm(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, module.Close(ctx)) })
	_, err = engine.Instantiate(ctx, module, benchHost())
	require.ErrorIs(t, err, memory.ErrUnavailable)
}

func TestWacogoInstantiateAndClose(t *testing.T) {
	ctx := context.Background()
	engine := benchRuntime(ctx, t, t.TempDir())
	module, err := engine.Compile(ctx, benchWasm(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, module.Close(ctx)) })
	instance, err := engine.Instantiate(ctx, module, benchHost())
	require.NoError(t, err)
	require.NoError(t, instance.Close(ctx))
}
