package runtime_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"
)

func TestCacheEntriesCountsCompiledModules(t *testing.T) {
	ctx := context.Background()
	engine := newEngine(ctx, t, benchConfig(t.TempDir(), memory.GlobalLimit))
	before, err := engine.CacheEntries()
	require.NoError(t, err)

	module := compileFixture(ctx, t, engine, benchFixture)
	require.NoError(t, module.Close(ctx))
	after, err := engine.CacheEntries()

	require.NoError(t, err)
	require.Equal(t, 0, before)
	require.Equal(t, 1, after)
}
