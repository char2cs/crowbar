package lsp_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	accesslsp "github.com/char2cs/crowbar/api/internal/app/access/lsp"
)

func TestOpener_KeysEngineSessionByThreadCwd(t *testing.T) {
	ctx := context.Background()
	engine := &fakeEngine{}
	threads := fakeThreads{threadA: repoCwd}

	err := accesslsp.NewOpener(engine, threads).DidOpen(ctx, threadA, file, "go", "package main")
	require.NoError(t, err)

	require.Equal(t, []session{{cwd: repoCwd, worktreePath: repoCwd}}, engine.seen)
}
