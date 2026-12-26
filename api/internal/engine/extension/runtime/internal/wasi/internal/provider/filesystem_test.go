package provider

import (
	"context"
	"testing"

	"github.com/partite-ai/wacogo"
)

func TestWasiFilesystemPreopensNothing(t *testing.T) {
	ctx := context.Background()
	engine := newTestEngine(ctx, t)
	ioLink, err := NewIO(ctx, engine)
	if err != nil {
		t.Fatalf("newIoProvider: %v", err)
	}
	clock, err := NewClock(ctx, engine, ioLink)
	if err != nil {
		t.Fatalf("newClockProvider: %v", err)
	}
	filesystem, err := NewFilesystem(ctx, engine, ioLink, clock)
	if err != nil {
		t.Fatalf("newFilesystemProvider: %v", err)
	}
	defer closeAll(ctx, t, filesystem, clock, ioLink)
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
