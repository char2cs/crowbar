package writer

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestThreads_PutThread(t *testing.T) {
	built := openLayers(t)
	seedImportedFolder(t, built, "threads-folder")
	root := t.TempDir()
	threads, err := Threads{Importer: built.Agent.Importer}.Open(t.Context(), built.Adapters.Home())
	require.NoError(t, err)
	created := time.Date(2026, time.December, 1, 2, 3, 4, 0, time.UTC)

	require.NoError(t, threads.PutThread(t.Context(), intake.ThreadWrite{
		Record: domainthread.Record{
			ID: "imported-thread", Space: "imported-space", Title: "Old chat", CreatedAt: created, Cwd: root,
			ProviderID: "claude", Surface: string(agent.SurfaceChat),
		},
		Placement: folder.Placement{Folder: "threads-folder"},
	}))

	thread, err := built.Agent.ThreadReader.Get(t.Context(), "imported-thread")
	require.NoError(t, err)
	assert.Equal(t, "Old chat", thread.Title)
	assert.Equal(t, root, thread.Cwd)
	assert.NoError(t, threads.Close())
}
