package loader

import (
	"context"
	"testing"

	"github.com/partite-ai/wacogo"
	"github.com/stretchr/testify/require"
)

func TestCompiledCloseStopsInstantiation(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module, err := linker.Compile(ctx, fixtureBytes(t, rustFixture))
	require.NoError(t, err)
	require.NoError(t, module.Close(ctx))
	require.NoError(t, module.Close(ctx))
	component, err := module.Instantiate(ctx)
	require.Nil(t, component)
	require.ErrorIs(t, err, wacogo.ErrComponentClosed)
}
