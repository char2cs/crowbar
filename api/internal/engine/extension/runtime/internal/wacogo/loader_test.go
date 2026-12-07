package wacogo

import (
	"context"
	"fmt"
	"testing"

	"github.com/partite-ai/wacogo/wasmtools"
	"github.com/stretchr/testify/require"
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

func TestLoaderCompileFixtures(t *testing.T) {
	for _, fixture := range fixtureNames() {
		t.Run(fixture, func(t *testing.T) {
			ctx := context.Background()
			loader := newTestLoader(ctx, t)
			module := compileFixture(ctx, t, loader, fixture)
			require.NotNil(t, module)
		})
	}
}

func TestLoaderCompileRejectsImportsOutsideTheWorld(t *testing.T) {
	tests := []struct {
		name       string
		importName string
	}{
		{name: "sockets", importName: "wasi:sockets/tcp@0.2.0"},
		{name: "http", importName: "wasi:http/types@0.2.0"},
		{name: "insecure random", importName: "wasi:random/insecure@0.2.0"},
		{name: "unknown interface", importName: "acme:thing/widget@1.0.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			loader := newTestLoader(ctx, t)
			module, err := loader.Compile(ctx, parseImporter(ctx, t, tt.importName))
			require.Nil(t, module)
			var rejected *ImportCheckError
			require.ErrorAs(t, err, &rejected)
			require.Equal(t, tt.importName, rejected.Name)
			require.ErrorContains(t, err, tt.importName)
		})
	}
}

func TestLoaderCompileRejectsInvalidBinaries(t *testing.T) {
	tests := []struct {
		name string
		wasm []byte
	}{
		{name: "empty"},
		{name: "garbage", wasm: []byte("not a component")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			loader := newTestLoader(ctx, t)
			module, err := loader.Compile(ctx, tt.wasm)
			require.Nil(t, module)
			require.ErrorContains(t, err, "compile component")
		})
	}
}

func TestLoaderInstantiateReportsComponentsWithoutTheGuestExport(t *testing.T) {
	ctx := context.Background()
	loader := newTestLoader(ctx, t)
	module, err := loader.Compile(ctx, parseImporter(ctx, t, "wasi:io/poll@0.2.0"))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, module.Close(ctx)) })
	instance, err := loader.Instantiate(ctx, module, Imports{}, nil)
	require.Nil(t, instance)
	require.Error(t, err)
}
