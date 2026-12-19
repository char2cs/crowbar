package lsp_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	accesslsp "github.com/char2cs/crowbar/api/internal/app/access/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

func TestNavigator_KeysEngineSessionByThreadCwd(t *testing.T) {
	ctx := context.Background()
	engine := &fakeEngine{}
	threads := fakeThreads{threadA: repoCwd}

	_, err := accesslsp.NewNavigator(engine, threads).Rename(ctx, threadA, file, span.Position{}, "x")
	require.NoError(t, err)

	require.Equal(t, []session{{cwd: repoCwd, worktreePath: repoCwd}}, engine.seen)
}
