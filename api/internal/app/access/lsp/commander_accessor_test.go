package lsp_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	accesslsp "github.com/char2cs/crowbar/api/internal/app/access/lsp"
)

func TestCommander_KeysEngineSessionByThreadCwd(t *testing.T) {
	ctx := context.Background()
	engine := &fakeEngine{}
	threads := fakeThreads{threadA: repoCwd}

	_, err := accesslsp.NewCommander(engine, threads).ExecuteCommand(ctx, threadA, file, "cmd", nil)
	require.NoError(t, err)

	require.Equal(t, []session{{cwd: repoCwd, worktreePath: repoCwd}}, engine.seen)
}
