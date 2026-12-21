package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func checkMigrateSpaces_PutSpaceAndFolder(
	t *testing.T,
	built layers,
) {
	args, err := importArgs(t.Context(), testEnv(t), built)
	require.NoError(t, err)

	seedImportedFolder(t, built, args, "spaces-folder")

	got, err := built.repos.Space.Reader.Get(t.Context(), "imported-space")
	require.NoError(t, err)
	assert.Equal(t, "Imported", got.Name)
	tree, err := built.repos.Folder.Tree(t.Context(), "imported-space")
	require.NoError(t, err)
	_, found := tree.Tree.Folder("spaces-folder")
	assert.True(t, found)
}
