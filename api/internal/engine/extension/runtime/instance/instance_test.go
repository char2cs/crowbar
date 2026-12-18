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
