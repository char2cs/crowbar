package wacogo

import (
	"bytes"
	"context"
	"testing"

	"github.com/partite-ai/wacogo"
	"github.com/stretchr/testify/require"
)

func TestLoaderModuleCloseStopsInstantiation(t *testing.T) {
	ctx := context.Background()
	loader := newTestLoader(ctx, t)
	module, err := loader.Compile(ctx, fixtureBytes(t, rustFixture))
	require.NoError(t, err)
	require.NoError(t, module.Close(ctx))
	require.NoError(t, module.Close(ctx))
	instance, err := loader.Instantiate(ctx, module, withHostBasics(Imports{}), &bytes.Buffer{})
	require.Nil(t, instance)
	require.ErrorIs(t, err, wacogo.ErrComponentClosed)
}
