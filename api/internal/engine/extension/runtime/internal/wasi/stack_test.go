package wasi

import (
	"bytes"
	"context"
	"testing"

	"github.com/partite-ai/wacogo"
	"github.com/stretchr/testify/require"
)

func TestInstanceStubLinksTheAllowedImports(t *testing.T) {
	ctx := context.Background()
	engine := wacogo.NewEngine(ctx)
	t.Cleanup(func() { require.NoError(t, engine.Close(ctx)) })
	stub, err := New(ctx, engine, &bytes.Buffer{})
	require.NoError(t, err)
	require.Len(t, stub.Imports(), len(Allowed()))
	require.NoError(t, stub.Close(ctx))
}

func TestInstanceStubCloseToleratesPartialOpen(t *testing.T) {
	require.NoError(t, (&stack{}).Close(context.Background()))
}
