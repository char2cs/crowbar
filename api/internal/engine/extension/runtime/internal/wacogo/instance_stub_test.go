package wacogo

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
	stub, err := newInstanceStub(ctx, engine, &bytes.Buffer{})
	require.NoError(t, err)
	require.Len(t, stub.Imports(), len(versionedWASIImports()))
	require.NoError(t, stub.Close(ctx))
}

func TestInstanceStubCloseToleratesPartialOpen(t *testing.T) {
	require.NoError(t, (&instanceStub{}).Close(context.Background()))
}
