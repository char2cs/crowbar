package agent_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func importedThread() agent.ImportedThread {
	return agent.ImportedThread{
		ID:                      "old",
		Space:                   spaceID,
		Placement:               folder.Placement{Folder: folderKey, ParentThread: "parent", Order: 2},
		Title:                   "Old chat",
		TitleLocked:             true,
		CreatedAt:               time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		Cwd:                     "/old/cwd",
		ProviderID:              claude,
		Model:                   "opus",
		Effort:                  "high",
		PermissionLevel:         "plan",
		PermissionLevelExplicit: true,
		Surface:                 agent.SurfaceChat,
	}
}

func TestImporterPut_StoresTheRecordAndItsPlacement(t *testing.T) {
	w := newWorld(t)
	imported := importedThread()

	err := w.agent.Importer().Put(t.Context(), imported)

	require.NoError(t, err)
	record, err := w.agent.Threads().Get(t.Context(), "old")
	require.NoError(t, err)
	assert.Equal(t, agent.Thread{
		ID:                      "old",
		SpaceID:                 spaceID,
		Title:                   "Old chat",
		TitleLocked:             true,
		CreatedAt:               imported.CreatedAt,
		Cwd:                     "/old/cwd",
		ProviderID:              claude,
		Model:                   "opus",
		Effort:                  "high",
		PermissionLevel:         "plan",
		PermissionLevelExplicit: true,
		Surface:                 agent.SurfaceChat,
		State:                   "ready",
	}, record)
	assert.Equal(t, []placed{{thread: "old", placement: imported.Placement}}, w.placement.placed)
}

func TestImporterPut_IsIdempotent(t *testing.T) {
	w := newWorld(t)
	require.NoError(t, w.agent.Importer().Put(t.Context(), importedThread()))

	err := w.agent.Importer().Put(t.Context(), importedThread())

	require.NoError(t, err)
	assert.Len(t, w.placement.placed, 1)
}

func TestImporterPut_RefusesAnUnknownSurface(t *testing.T) {
	w := newWorld(t)
	imported := importedThread()
	imported.Surface = "voice"

	err := w.agent.Importer().Put(t.Context(), imported)

	require.ErrorContains(t, err, "unknown surface")
}

func TestImporterMintOwner_StartsAReadyThreadInTheFolderAndIsIdempotent(t *testing.T) {
	w := newWorld(t)
	owner := agent.ImportedOwner{ID: "owner-w1", Space: spaceID, Folder: folderKey}

	require.NoError(t, w.agent.Importer().MintOwner(t.Context(), owner))
	require.NoError(t, w.agent.Importer().MintOwner(t.Context(), owner))

	record, err := w.agent.Threads().Get(t.Context(), "owner-w1")
	require.NoError(t, err)
	assert.Equal(t, "ready", record.State)
	assert.Equal(t, folderDir, record.Cwd)
	assert.Equal(t, []placed{{thread: "owner-w1", placement: folder.Placement{Folder: folderKey}}}, w.placement.placed)
}
