package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func checkMigrateMoves_MoveThreadToFolder(
	t *testing.T,
	built builtStack,
) {
	args, err := importArgs(t.Context(), testEnv(t), built.Layers)
	require.NoError(t, err)
	seedImportedFolder(t, built.Layers, args, "moves-from")
	to, err := folder.New("moves-to", "imported-space", folder.UserOwner(), "")
	require.NoError(t, err)
	to.Style.Label = "To"
	spaces, err := args.Spaces.Open(t.Context(), built.Adapters.Home())
	require.NoError(t, err)
	require.NoError(t, spaces.PutFolder(t.Context(), to))
	threads, err := args.Threads.Open(t.Context(), built.Adapters.Home())
	require.NoError(t, err)
	require.NoError(t, threads.PutThread(t.Context(), migration.ThreadWrite{
		Record:    migration.ThreadRecord{ID: "moves-thread", Space: "imported-space", Cwd: t.TempDir(), ProviderID: "claude", Surface: "chat"},
		Placement: folder.Placement{Folder: "moves-from"},
	}))

	require.NoError(t, args.Moves.Move(t.Context(), "moves-thread", "moves-to"))

	at, found, err := built.Repos.Folder.Placement(t.Context(), "imported-space", "moves-thread")
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, "moves-to", at.Folder)
}
