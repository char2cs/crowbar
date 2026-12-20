package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func checkMigrateSpaces_PutSpaceAndFolder(
	t *testing.T,
	built builtStack,
) {
	args, err := importArgs(t.Context(), testEnv(t), built.Layers)
	require.NoError(t, err)

	seedImportedFolder(t, built.Layers, args, "spaces-folder")

	got, err := built.Repos.SpaceReader.Get(t.Context(), "imported-space")
	require.NoError(t, err)
	assert.Equal(t, "Imported", got.Name)
	tree, err := built.Repos.Folder.Tree(t.Context(), "imported-space")
	require.NoError(t, err)
	_, found := tree.Tree.Folder("spaces-folder")
	assert.True(t, found)
}
