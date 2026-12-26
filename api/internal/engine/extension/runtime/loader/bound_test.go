package loader

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/partite-ai/wacogo"
	"github.com/partite-ai/wacogo/wasmtools"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/check"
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
			var rejected *check.ImportError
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

const (
	wallClockImporter = `(component (import "wasi:clocks/wall-clock@%s" (instance
		(type $datetime (record (field "seconds" u64) (field "nanoseconds" u32)))
		(export "datetime" (type $exported (eq $datetime)))
		(export "now" (func (result $exported)))
		(export "resolution" (func (result $exported))))))`
	exitImporter = `(component (import "wasi:cli/exit@%s" (instance
		(export "exit" (func (param "status" (result)))))))`
)

func TestLoaderLinksWASIImportsAtAnyPatchVersion(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		version string
		wantErr bool
	}{
		{name: "wall clock 0.2.0", source: wallClockImporter, version: "0.2.0"},
		{name: "wall clock 0.2.12", source: wallClockImporter, version: "0.2.12"},
		{name: "exit 0.2.12", source: exitImporter, version: "0.2.12"},
		{name: "wall clock 0.3.0", source: wallClockImporter, version: "0.3.0", wantErr: true},
		{name: "wall clock 1.0.0", source: wallClockImporter, version: "1.0.0", wantErr: true},
		{name: "exit 0.3.0", source: exitImporter, version: "0.3.0", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			loader := newTestLoader(ctx, t)
			wasm := parseWASIImport(ctx, t, fmt.Appendf(nil, tt.source, tt.version))
			module, err := loader.Compile(ctx, wasm)
			require.Equal(t, tt.wantErr, err != nil)
			closeInstantiated(ctx, t, loader, module)
		})
	}
}

func parseWASIImport(
	ctx context.Context,
	t *testing.T,
	text []byte,
) []byte {
	t.Helper()
	tool, err := wasmtools.Default(ctx)
	require.NoError(t, err)
	wasm, err := tool.Parse(ctx, text)
	require.NoError(t, err)
	return wasm
}

func closeInstantiated(
	ctx context.Context,
	t *testing.T,
	loader *testLoader,
	module Module,
) {
	t.Helper()
	if module == nil {
		return
	}
	t.Cleanup(func() { require.NoError(t, module.Close(ctx)) })
	hosts, err := loader.Open(ctx)
	require.NoError(t, err)
	component, err := module.Instantiate(ctx, hosts.Options()...)
	require.NoError(t, err)
	require.NoError(t, component.Close(ctx))
	require.NoError(t, hosts.Close(ctx))
}

const (
	fixtureDir    = "../testdata/guests/build"
	rustFixture   = "rust.wasm"
	tinygoFixture = "tinygo.wasm"
)

func fixtureNames() (names []string) {
	return []string{rustFixture, tinygoFixture}
}

func fixtureBytes(
	tb testing.TB,
	name string,
) (
	wasm []byte,
) {
	tb.Helper()
	wasm, err := os.ReadFile(filepath.Join(fixtureDir, name))
	require.NoError(tb, err, "build the guest fixtures with make -C ../testdata/guests")
	return wasm
}

type testLoader struct {
	Linker
	compile func(ctx context.Context, wasm []byte) (Module, error)
}

func (loader *testLoader) Compile(
	ctx context.Context,
	wasm []byte,
) (
	module Module,
	err error,
) {
	return loader.compile(ctx, wasm)
}

func newTestLoader(
	ctx context.Context,
	tb testing.TB,
) (
	loader *testLoader,
) {
	tb.Helper()
	engine := wacogo.NewEngine(ctx)
	tb.Cleanup(func() { require.NoError(tb, engine.Close(ctx)) })
	linker, compile, err := New(ctx, engine, io.Discard)
	require.NoError(tb, err)
	loader = &testLoader{Linker: linker, compile: compile}
	tb.Cleanup(func() { require.NoError(tb, loader.Close(ctx)) })
	return loader
}

func compileFixture(
	ctx context.Context,
	tb testing.TB,
	loader *testLoader,
	name string,
) (
	module Module,
) {
	tb.Helper()
	module, err := loader.Compile(ctx, fixtureBytes(tb, name))
	require.NoError(tb, err)
	tb.Cleanup(func() { require.NoError(tb, module.Close(ctx)) })
	return module
}

func TestNewServesBothConsumers(t *testing.T) {
	ctx := context.Background()
	loader := newTestLoader(ctx, t)
	hosts, err := loader.Open(ctx)
	require.NoError(t, err)
	require.NoError(t, hosts.Close(ctx))
	caller, err := loader.Caller(ctx)
	require.NoError(t, err)
	require.NoError(t, caller.Close(ctx))
	module, err := loader.Compile(ctx, []byte("not a component"))
	require.Nil(t, module)
	require.Error(t, err)
}
