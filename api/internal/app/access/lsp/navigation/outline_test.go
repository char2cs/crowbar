package navigation_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/lsp/navigation"
)

func TestOutline_KeysEngineSessionByThreadCwd(t *testing.T) {
	ctx := context.Background()
	engine := &fakeEngine{}
	threads := fakeThreads{threadA: repoCwd}

	_, err := navigation.New(engine, threads.Cwd).DocumentSymbol(ctx, threadA, file)
	require.NoError(t, err)

	require.Equal(t, []session{{cwd: repoCwd, worktreePath: repoCwd}}, engine.seen)
}
