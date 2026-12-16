package internal

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension"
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

func TestExtensionStores_SaveAConstraintBesideIdempotencyRows(t *testing.T) {
	stores, err := extensionStores(fullLayers(t))
	require.NoError(t, err)
	ctx := context.Background()

	require.NoError(t, stores.Idempotency.Save(ctx, extension.IdempotencyRecord{Key: "k"}))
	require.NoError(t, stores.Constraints.Save(ctx, extension.ConstraintRecord{Extension: "git", Folders: []byte("{}")}))
	found, err := stores.Constraints.FindByKey(ctx, "git")

	require.NoError(t, err)
	require.NotNil(t, found)
	assert.Equal(t, "git", found.Extension)
}
