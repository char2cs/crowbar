package wacogo

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/partite-ai/wacogo"
	"github.com/partite-ai/wacogo/wasmtools"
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

func TestAllowedWASIImports(t *testing.T) {
	want := []string{
		"wasi:io/error",
		"wasi:io/poll",
		"wasi:io/streams",
		"wasi:cli/environment",
		"wasi:cli/exit",
		"wasi:cli/stdin",
		"wasi:cli/stdout",
		"wasi:cli/stderr",
		"wasi:cli/terminal-input",
		"wasi:cli/terminal-output",
		"wasi:cli/terminal-stdin",
		"wasi:cli/terminal-stdout",
		"wasi:cli/terminal-stderr",
		"wasi:filesystem/types",
		"wasi:filesystem/preopens",
		"wasi:clocks/monotonic-clock",
	}
	got := AllowedWASIImports()
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("AllowedWASIImports = %v, want %v", got, want)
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
	for _, allowed := range AllowedWASIImports() {
		tests = append(tests, importCase{name: allowed, importName: allowed + "@0.2.0"})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkImportCase(ctx, t, engine, tt) })
	}
}
