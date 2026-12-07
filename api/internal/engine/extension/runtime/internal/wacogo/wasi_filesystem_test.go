package wacogo

import (
	"context"
	"testing"

	"github.com/partite-ai/wacogo"
)

func TestWasiFilesystemPreopensNothing(t *testing.T) {
	ctx := context.Background()
	engine := newTestEngine(ctx, t)
	wasiIo, err := NewWasiIo(ctx, engine)
	if err != nil {
		t.Fatalf("NewWasiIo: %v", err)
	}
	clock, err := NewWasiClock(ctx, engine, wasiIo)
	if err != nil {
		t.Fatalf("NewWasiClock: %v", err)
	}
	filesystem, err := NewWasiFilesystem(ctx, engine, wasiIo, clock)
	if err != nil {
		t.Fatalf("NewWasiFilesystem: %v", err)
	}
	defer closeAll(ctx, t, filesystem, clock, wasiIo)
	results, err := filesystem.preopens.Core().ExportedFunc("get-directories").Call(ctx)
	if err != nil {
		t.Fatalf("get-directories: %v", err)
	}
	if got := firstResult[*wacogo.ValList](t, results).Len(); got != 0 {
		t.Fatalf("get-directories returned %d directories, want 0", got)
	}
	const wantImports = 2
	if got := len(filesystem.Imports()); got != wantImports {
		t.Fatalf("len(Imports) = %d, want %d", got, wantImports)
	}
}
