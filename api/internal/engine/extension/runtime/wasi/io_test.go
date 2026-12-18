package wasi

import (
	"bytes"
	"context"
	"testing"

	"github.com/partite-ai/wacogo"
)

type closer interface {
	Close(ctx context.Context) error
}

func newTestEngine(
	ctx context.Context,
	t *testing.T,
) (
	engine *wacogo.Engine,
) {
	t.Helper()
	engine = wacogo.NewEngine(ctx)
	t.Cleanup(func() { closeAll(ctx, t, engine) })
	return engine
}

func closeAll(
	ctx context.Context,
	t *testing.T,
	closers ...closer,
) {
	t.Helper()
	for _, target := range closers {
		if err := target.Close(ctx); err != nil {
			t.Errorf("close: %v", err)
		}
	}
}

func firstResult[T wacogo.Val](
	t *testing.T,
	results []wacogo.Val,
) (
	value T,
) {
	t.Helper()
	value, ok := results[0].(T)
	if !ok {
		t.Fatalf("result is %T, want %T", results[0], value)
	}
	return value
}

func newTestStub(
	ctx context.Context,
	t *testing.T,
	engine *wacogo.Engine,
) (
	imports []wacogo.InstantiateOption,
) {
	t.Helper()
	wasiIo, err := newWasiIo(ctx, engine)
	if err != nil {
		t.Fatalf("newWasiIo: %v", err)
	}
	clock, err := newWasiClock(ctx, engine, wasiIo)
	if err != nil {
		t.Fatalf("newWasiClock: %v", err)
	}
	filesystem, err := newWasiFilesystem(ctx, engine, wasiIo, clock)
	if err != nil {
		t.Fatalf("newWasiFilesystem: %v", err)
	}
	cli, err := newWasiCli(ctx, engine, wasiIo, &bytes.Buffer{}, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("newWasiCli: %v", err)
	}
	t.Cleanup(func() { closeAll(ctx, t, cli, filesystem, clock, wasiIo) })
	imports = append(imports, wasiIo.Imports()...)
	imports = append(imports, clock.Imports()...)
	imports = append(imports, filesystem.Imports()...)
	return append(imports, cli.Imports()...)
}

func TestWasiIoImports(t *testing.T) {
	ctx := context.Background()
	engine := newTestEngine(ctx, t)
	wasiIo, err := newWasiIo(ctx, engine)
	if err != nil {
		t.Fatalf("newWasiIo: %v", err)
	}
	const wantImports = 3
	if got := len(wasiIo.Imports()); got != wantImports {
		t.Fatalf("len(Imports) = %d, want %d", got, wantImports)
	}
	closeAll(ctx, t, wasiIo)
}
