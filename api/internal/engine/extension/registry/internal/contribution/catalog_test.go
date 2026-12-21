package contribution_test

import (
	"errors"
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

type testCatalogCase struct {
	name         string
	run          func(catalog *contribution.Catalog) error
	wantErr      bool
	wantRevision uint64
	wantIDs      []string
	wantName     string
}

func TestCatalog(t *testing.T) {
	updated := entry("git")
	updated.Name = "Git 2"
	uiOnly := contribution.Entry{
		ID:       "board",
		Name:     "Board",
		UIDigest: "sha256:board",
		Contributions: contribution.Set{
			Views: []contribution.View{{ID: "board", Entry: "ui/index.html", For: "folder"}},
		},
	}
	badView := entry("git")
	badView.Contributions.Views = []contribution.View{{ID: "board", Entry: "ui/index.html", For: "space"}}
	tests := []testCatalogCase{
		{"starts empty", func(*contribution.Catalog) error { return nil }, false, 0, []string{}, ""},
		{"enable lists the extension and advances the revision", func(c *contribution.Catalog) error {
			return errors.Join(c.Enable(entry("git")), c.Enable(entry("flow")))
		}, false, 2, []string{"git", "flow"}, "git"},
		{"enable again replaces in place", func(c *contribution.Catalog) error {
			return errors.Join(c.Enable(entry("git")), c.Enable(entry("flow")), c.Enable(updated))
		}, false, 3, []string{"git", "flow"}, "Git 2"},
		{"disable removes the contributions", func(c *contribution.Catalog) error {
			err := c.Enable(entry("git"))
			c.Disable("git")
			return err
		}, false, 2, []string{}, ""},
		{"disabling an unlisted extension changes nothing", func(c *contribution.Catalog) error {
			err := c.Enable(entry("git"))
			c.Disable("ghost")
			return err
		}, false, 1, []string{"git"}, "git"},
		{"lists an extension with only UI", func(c *contribution.Catalog) error {
			return c.Enable(uiOnly)
		}, false, 1, []string{"board"}, "Board"},
		{"refuses a bad view and keeps the revision", func(c *contribution.Catalog) error {
			return c.Enable(badView)
		}, true, 0, []string{}, ""},
		{"refuses a nameless entry and keeps the revision", func(c *contribution.Catalog) error {
			return c.Enable(entry(""))
		}, true, 0, []string{}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.exercise)
	}
}

func (tt testCatalogCase) exercise(
	t *testing.T,
) {
	catalog := contribution.NewCatalog()

	err := tt.run(catalog)

	requireRejection(t, err, tt.wantErr)
	snapshot := catalog.Snapshot()
	assert.Equal(t, tt.wantRevision, snapshot.Revision)
	assert.Equal(t, tt.wantIDs, ids(snapshot))
	if tt.wantName != "" {
		assert.Equal(t, tt.wantName, snapshot.Entries[0].Name)
	}
}

func TestCatalogSnapshotIsNotAffectedByLaterChanges(t *testing.T) {
	catalog := contribution.NewCatalog()
	require.NoError(t, catalog.Enable(entry("git")))
	held := catalog.Snapshot()

	catalog.Disable("git")

	assert.Equal(t, []string{"git"}, ids(held))
}

func requireRejection(
	t *testing.T,
	err error,
	rejected bool,
) {
	t.Helper()
	if rejected {
		require.ErrorIs(t, err, contribution.ErrRejected)
		return
	}
	require.NoError(t, err)
}
