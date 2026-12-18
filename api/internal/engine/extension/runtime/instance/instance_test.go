package instance

import (
	"context"
	"fmt"
	"testing"

	"github.com/partite-ai/wacogo/wasmtools"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

const importerSource = `(component (import %q (instance (export "probe" (func)))))`

func parseImporter(
	ctx context.Context,
	t *testing.T,
	importName string,
) (
	wasm []byte,
) {
	t.Helper()
	tool, err := wasmtools.Default(ctx)
	require.NoError(t, err)
	wasm, err = tool.Parse(ctx, fmt.Appendf(nil, importerSource, importName))
	require.NoError(t, err)
	return wasm
}

func TestNewReportsComponentsWithoutTheGuestExport(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module, err := linker.Compile(ctx, parseImporter(ctx, t, "wasi:io/poll@0.2.0"))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, module.Close(ctx)) })
	built, err := New(ctx, linker, module, wit.Imports{}, testAccount(t))
	require.Nil(t, built)
	require.Error(t, err)
}

func TestInstanceSharesBindingsAndClosesIdempotently(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module := compileFixture(ctx, t, linker, rustFixture)
	imports := withHostBasics(wit.Imports{})
	first, err := New(ctx, linker, module, imports, testAccount(t))
	require.NoError(t, err)
	second, err := New(ctx, linker, module, imports, testAccount(t))
	require.NoError(t, err)
	require.NoError(t, first.Close(ctx))
	require.NoError(t, first.Close(ctx))
	results, err := second.Call(ctx, "action", "still-works", testContext(), "")
	require.NoError(t, err)
	require.Equal(t, "still-works", actionOutcome(t, results).Ok.Value)
	require.NoError(t, second.Close(ctx))
}
