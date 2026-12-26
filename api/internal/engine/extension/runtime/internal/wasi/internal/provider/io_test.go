package provider

import (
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

func TestWasiIoImports(t *testing.T) {
	ctx := context.Background()
	engine := newTestEngine(ctx, t)
	ioLink, err := NewIO(ctx, engine)
	if err != nil {
		t.Fatalf("newIoProvider: %v", err)
	}
	const wantImports = 3
	if got := len(ioLink.Imports()); got != wantImports {
		t.Fatalf("len(Imports) = %d, want %d", got, wantImports)
	}
	closeAll(ctx, t, ioLink)
}
