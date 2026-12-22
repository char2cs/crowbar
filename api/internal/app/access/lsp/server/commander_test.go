package server_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/lsp/server"
)

func TestCommander_KeysEngineSessionByThreadCwd(t *testing.T) {
	ctx := context.Background()
	engine := &fakeEngine{}
	threads := fakeThreads{threadA: repoCwd}

	accessor, _ := server.New(engine, threads.Cwd)
	_, err := accessor.ExecuteCommand(ctx, threadA, file, "cmd", nil)
	require.NoError(t, err)

	require.Equal(t, []session{{cwd: repoCwd, worktreePath: repoCwd}}, engine.seen)
}
