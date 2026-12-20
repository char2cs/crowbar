package internal

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func checkMigrateThreads_PutThread(
	t *testing.T,
	built builtStack,
) {
	args, err := importArgs(t.Context(), testEnv(t), built.Layers)
	require.NoError(t, err)
	seedImportedFolder(t, built.Layers, args, "threads-folder")
	root := t.TempDir()
	threads, err := args.Threads.Open(t.Context(), built.Adapters.Home())
	require.NoError(t, err)
	created := time.Date(2026, time.December, 1, 2, 3, 4, 0, time.UTC)

	require.NoError(t, threads.PutThread(t.Context(), migration.ThreadWrite{
		Record: migration.ThreadRecord{
			ID: "imported-thread", Space: "imported-space", Title: "Old chat", CreatedAt: created, Cwd: root,
			ProviderID: "claude", Surface: string(agent.SurfaceChat),
		},
		Placement: folder.Placement{Folder: "threads-folder"},
	}))

	thread, err := built.Agent.Threads().Get(t.Context(), "imported-thread")
	require.NoError(t, err)
	assert.Equal(t, "Old chat", thread.Title)
	assert.Equal(t, root, thread.Cwd)
	assert.NoError(t, threads.Close())
}
