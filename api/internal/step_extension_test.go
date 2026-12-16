package internal

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenExtension_BuildsTheExtensionHost(t *testing.T) {
	built := fullLayers(t)

	assert.True(t, built.extension != nil && built.storage != nil)
}

func TestOpenExtension_CreatesTheDecorationTables(t *testing.T) {
	built := fullLayers(t)

	snapshot, err := built.extension.Decorations(context.Background(), "space")

	require.NoError(t, err)
	assert.Empty(t, snapshot)
}
