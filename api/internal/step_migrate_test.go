package internal

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestImportArgs_WriteIntoTheRealStores(t *testing.T) {
	in := fullLayers(t)
	args, err := importArgs(t.Context(), testEnv(t), in)
	require.NoError(t, err)
	root := t.TempDir()
	user, err := folder.New("imported-folder", "imported-space", folder.UserOwner(), "")
	require.NoError(t, err)
	user.Style.Label = "Imported"
	spaces, err := args.Spaces.Open(t.Context(), in.adapters.Home())
	require.NoError(t, err)

	require.NoError(t, spaces.PutSpace(t.Context(), space.Space{ID: "imported-space", Name: "Imported", Root: root}))
	require.NoError(t, spaces.PutFolder(t.Context(), user))
	threads, err := args.Threads.Open(t.Context(), in.adapters.Home())
	require.NoError(t, err)
	created := time.Date(2026, time.December, 1, 2, 3, 4, 0, time.UTC)
	require.NoError(t, threads.PutThread(t.Context(), migration.ThreadWrite{
		Record: migration.ThreadRecord{
			ID: "imported-thread", Space: "imported-space", Title: "Old chat", CreatedAt: created, Cwd: root,
			ProviderID: "claude", Surface: string(agent.SurfaceChat),
		},
		Placement: folder.Placement{Folder: "imported-folder"},
	}))

	got, err := in.repos.SpaceReader.Get(t.Context(), "imported-space")
	require.NoError(t, err)
	assert.Equal(t, "Imported", got.Name)
	thread, err := in.agent.Threads().Get(t.Context(), "imported-thread")
	require.NoError(t, err)
	assert.Equal(t, "Old chat", thread.Title)
	assert.Equal(t, root, thread.Cwd)
}
