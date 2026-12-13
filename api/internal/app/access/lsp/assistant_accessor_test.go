package lsp_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	accesslsp "github.com/char2cs/crowbar/api/internal/app/access/lsp"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

func TestAssistant_KeysEngineSessionByThreadCwd(t *testing.T) {
	ctx := context.Background()
	engine := &fakeEngine{}
	threads := fakeThreads{threadA: repoCwd}

	_, err := accesslsp.NewAssistant(engine, threads).Completion(ctx, threadA, file, domlsp.Position{})

	require.NoError(t, err)

	require.Equal(t, []session{{cwd: repoCwd, worktreePath: repoCwd}}, engine.seen)
}
