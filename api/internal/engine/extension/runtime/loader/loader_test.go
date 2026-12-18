package loader

import (
	"context"
	"io"
	"testing"

	"github.com/partite-ai/wacogo"
	"github.com/stretchr/testify/require"
)

func TestNewServesBothConsumers(t *testing.T) {
	ctx := context.Background()
	engine := wacogo.NewEngine(ctx)
	t.Cleanup(func() { require.NoError(t, engine.Close(ctx)) })
	built, err := New(ctx, engine, io.Discard)
	require.NoError(t, err)
	var compiler Compiler = built
	var linker Linker = built
	hosts, err := linker.Open(ctx)
	require.NoError(t, err)
	require.NoError(t, hosts.Close(ctx))
	caller, err := linker.Caller(ctx)
	require.NoError(t, err)
	require.NoError(t, caller.Close(ctx))
	_, err = compiler.Compile(ctx, []byte("not a component"))
	require.Error(t, err)
	require.NoError(t, compiler.Close(ctx))
}
