package migration

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestDataItems(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "chats/c2/relay/r.json", "r")
	testutil.WriteFile(t, h, "chats/c1/attachments/a.png", "a")
	testutil.WriteFile(t, h, "chats/c1/prompt-requests/p.json", "p")
	testutil.WriteFile(t, h, "chats/c3/notes.txt", "not a thread directory")
	testutil.WriteFile(t, h, "projects/p/r/workspaces/c1/storages/buf", "b")
	testutil.WriteFile(t, h, "projects/p/r/workspaces/c4/worktree/file", "checkout")

	items, err := dataItems(h)

	require.NoError(t, err)
	got := map[string][]string{}
	for _, item := range items {
		for _, source := range item.sources {
			rel, err := filepath.Rel(h.Root(), source.to)
			require.NoError(t, err)
			got[item.thread] = append(got[item.thread], rel)
		}
	}
	assert.Equal(t, map[string][]string{
		"c1": {"threads/c1/prompt-requests", "threads/c1/attachments", "threads/c1/terminal"},
		"c2": {"threads/c2/relay"},
	}, got)
	assert.Equal(t, "c1", items[0].thread, "threads come in a stable order")
}

func TestDataItems_AHomeWithoutThreadDataHasNone(t *testing.T) {
	items, err := dataItems(testutil.FixtureHome(t))

	require.NoError(t, err)
	assert.Empty(t, items)
}
