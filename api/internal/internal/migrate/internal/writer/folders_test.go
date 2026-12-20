package writer

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	foldermigrate "github.com/char2cs/crowbar/api/internal/app/repository/folder/migrate"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func foldersOf(
	in stack.Layers,
) Folders {
	return Folders{Importer: foldermigrate.NewImporter(in.Repos.Folder), Owners: in.Agent.Importer()}
}

func TestFolders_PutFolderAndMintThread(t *testing.T) {
	built := openLayers(t)
	seedImportedFolder(t, built, "folders-root")
	session, err := foldersOf(built).Open(t.Context(), built.Adapters.Home())
	require.NoError(t, err)
	owned, err := folder.New("folders-owned", "imported-space", folder.UserOwner(), "")
	require.NoError(t, err)
	owned.Style.Label = "Owned"

	require.NoError(t, session.PutFolder(t.Context(), migration.FolderWrite{Folder: owned}))
	require.NoError(t, session.MintThread(t.Context(), migration.FolderThread{
		ID: "folders-thread", Space: "imported-space", Folder: "folders-owned",
	}))

	tree, err := built.Repos.Folder.Tree(t.Context(), "imported-space")
	require.NoError(t, err)
	_, found := tree.Tree.Folder("folders-owned")
	assert.True(t, found)
	thread, err := built.Agent.Threads().Get(t.Context(), "folders-thread")
	require.NoError(t, err)
	assert.Equal(t, "ready", thread.State)
	assert.NoError(t, session.Close())
}
