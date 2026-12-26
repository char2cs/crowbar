package wasi

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/partite-ai/wacogo"
	"github.com/partite-ai/wacogo/wasmtools"
	"github.com/stretchr/testify/require"
)

const (
	importerTemplate = `(component (import %q (instance %s)))`
	probeExport      = `(export "probe" (func))`
)

type importCase struct {
	name       string
	importName string
	body       string
	wantErr    bool
}

func instantiateImporter(
	ctx context.Context,
	t *testing.T,
	engine *wacogo.Engine,
	tt importCase,
) (
	err error,
) {
	t.Helper()
	tool, err := wasmtools.Default(ctx)
	if err != nil {
		t.Fatalf("wasmtools: %v", err)
	}
	binary, err := tool.Parse(ctx, fmt.Appendf(nil, importerTemplate, tt.importName, tt.body))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	component, err := engine.LoadComponent(ctx, strings.NewReader(string(binary)))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	instance, err := component.Instantiate(ctx, newTestStub(ctx, t, engine)...)
	if err != nil {
		return err
	}
	return instance.Close(ctx)
}

func checkImportCase(
	ctx context.Context,
	t *testing.T,
	engine *wacogo.Engine,
	tt importCase,
) {
	t.Helper()
	err := instantiateImporter(ctx, t, engine, tt)
	if (err != nil) != tt.wantErr {
		t.Fatalf("instantiate error = %v, wantErr %v", err, tt.wantErr)
	}
	if tt.wantErr && !strings.Contains(err.Error(), tt.importName) {
		t.Fatalf("error %q does not name import %q", err, tt.importName)
	}
}

func TestStubLinksExactlyTheAllowedImports(t *testing.T) {
	ctx := context.Background()
	engine := newTestEngine(ctx, t)
	tests := []importCase{
		{name: "sockets tcp", importName: "wasi:sockets/tcp@0.2.0", body: probeExport, wantErr: true},
		{name: "sockets network", importName: "wasi:sockets/network@0.2.0", body: probeExport, wantErr: true},
		{name: "http types", importName: "wasi:http/types@0.2.0", body: probeExport, wantErr: true},
		{name: "http outgoing handler", importName: "wasi:http/outgoing-handler@0.2.0", body: probeExport, wantErr: true},
		{name: "random insecure", importName: "wasi:random/insecure@0.2.0", body: probeExport, wantErr: true},
		{name: "wall clock", importName: "wasi:clocks/wall-clock@0.2.0", body: probeExport, wantErr: true},
		{name: "unknown interface", importName: "acme:thing/widget@1.0.0", body: probeExport, wantErr: true},
	}
	allowedImports := []string{
		"wasi:io/error", "wasi:io/poll", "wasi:io/streams",
		"wasi:cli/environment", "wasi:cli/exit",
		"wasi:cli/stdin", "wasi:cli/stdout", "wasi:cli/stderr",
		"wasi:cli/terminal-input", "wasi:cli/terminal-output",
		"wasi:cli/terminal-stdin", "wasi:cli/terminal-stdout", "wasi:cli/terminal-stderr",
		"wasi:filesystem/types", "wasi:filesystem/preopens",
		"wasi:clocks/monotonic-clock",
	}
	for _, allowed := range allowedImports {
		tests = append(tests, importCase{name: allowed, importName: allowed + "@0.2.0"})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkImportCase(ctx, t, engine, tt) })
	}
}

func newTestStub(
	ctx context.Context,
	t *testing.T,
	engine *wacogo.Engine,
) (
	imports []wacogo.InstantiateOption,
) {
	t.Helper()
	stub, err := New(ctx, engine, &bytes.Buffer{})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, stub.Close(ctx)) })
	return stub.Imports()
}

func newTestEngine(
	ctx context.Context,
	t *testing.T,
) (
	engine *wacogo.Engine,
) {
	t.Helper()
	engine = wacogo.NewEngine(ctx)
	t.Cleanup(func() { require.NoError(t, engine.Close(ctx)) })
	return engine
}
