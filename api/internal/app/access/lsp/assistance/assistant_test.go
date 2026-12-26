package assistance_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/lsp/assistance"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

func TestAssistant_KeysEngineSessionByThreadCwd(t *testing.T) {
	ctx := context.Background()
	engine := &fakeEngine{}
	threads := fakeThreads{threadA: repoCwd}

	accessor, _ := assistance.New(engine, threads.Cwd)
	_, err := accessor.Completion(ctx, threadA, file, span.Position{})

	require.NoError(t, err)

	require.Equal(t, []session{{cwd: repoCwd, worktreePath: repoCwd}}, engine.seen)
}
