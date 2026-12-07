package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func entry(id string) contribution.Entry {
	return contribution.Entry{ID: id, Name: id, UIDigest: "sha256:" + id, Contributions: validSet()}
}

func ids(snapshot contribution.Snapshot) (found []string) {
	found = make([]string, 0, len(snapshot.Entries))
	for _, held := range snapshot.Entries {
		found = append(found, held.ID)
	}
	return found
}

func TestCatalog_StartsEmpty(t *testing.T) {
	snapshot := contribution.NewCatalog().Snapshot()

	assert.Zero(t, snapshot.Revision)
	assert.Empty(t, snapshot.Entries)
}

func TestCatalog_EnableListsTheExtensionAndAdvancesTheRevision(t *testing.T) {
	catalog := contribution.NewCatalog()

	require.NoError(t, catalog.Enable(entry("git")))
	require.NoError(t, catalog.Enable(entry("flow")))

	snapshot := catalog.Snapshot()
	assert.Equal(t, uint64(2), snapshot.Revision)
	assert.Equal(t, []string{"git", "flow"}, ids(snapshot))
	assert.Equal(t, "sha256:git", snapshot.Entries[0].UIDigest)
}

func TestCatalog_EnableAgainReplacesInPlace(t *testing.T) {
	catalog := contribution.NewCatalog()
	require.NoError(t, catalog.Enable(entry("git")))
	require.NoError(t, catalog.Enable(entry("flow")))
	updated := entry("git")
	updated.Name = "Git 2"

	require.NoError(t, catalog.Enable(updated))

	snapshot := catalog.Snapshot()
	assert.Equal(t, uint64(3), snapshot.Revision)
	assert.Equal(t, []string{"git", "flow"}, ids(snapshot))
	assert.Equal(t, "Git 2", snapshot.Entries[0].Name)
}

func TestCatalog_DisableRemovesTheContributions(t *testing.T) {
	catalog := contribution.NewCatalog()
	require.NoError(t, catalog.Enable(entry("git")))

	catalog.Disable("git")

	snapshot := catalog.Snapshot()
	assert.Equal(t, uint64(2), snapshot.Revision)
	assert.Empty(t, snapshot.Entries)
}

func TestCatalog_DisablingAnExtensionThatIsNotListedChangesNothing(t *testing.T) {
	catalog := contribution.NewCatalog()
	require.NoError(t, catalog.Enable(entry("git")))

	catalog.Disable("ghost")

	assert.Equal(t, uint64(1), catalog.Snapshot().Revision)
}

func TestCatalog_ListsAnExtensionWithOnlyUI(t *testing.T) {
	catalog := contribution.NewCatalog()
	uiOnly := contribution.Entry{
		ID:       "board",
		Name:     "Board",
		UIDigest: "sha256:board",
		Contributions: contribution.Set{
			Views: []contribution.View{{ID: "board", Entry: "ui/index.html", For: "folder"}},
		},
	}

	require.NoError(t, catalog.Enable(uiOnly))

	assert.Equal(t, []string{"board"}, ids(catalog.Snapshot()))
}

func TestCatalog_EnableRefusesABadEntryAndKeepsTheRevision(t *testing.T) {
	catalog := contribution.NewCatalog()
	bad := entry("git")
	bad.Contributions.Views = []contribution.View{{ID: "board", Entry: "ui/index.html", For: "space"}}
	nameless := entry("")

	require.ErrorIs(t, catalog.Enable(bad), contribution.ErrRejected)
	require.ErrorIs(t, catalog.Enable(nameless), contribution.ErrRejected)

	snapshot := catalog.Snapshot()
	assert.Zero(t, snapshot.Revision)
	assert.Empty(t, snapshot.Entries)
}

func TestCatalog_SnapshotIsNotAffectedByLaterChanges(t *testing.T) {
	catalog := contribution.NewCatalog()
	require.NoError(t, catalog.Enable(entry("git")))
	held := catalog.Snapshot()

	catalog.Disable("git")

	assert.Equal(t, []string{"git"}, ids(held))
}
