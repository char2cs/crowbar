package reconcile_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func deliverAll(
	t *testing.T,
	r rig,
	facts []event.Fact,
) {
	t.Helper()
	for _, fact := range facts {
		require.NoError(t, r.deliver(t, fact))
	}
}

func TestFolderDeletedKillsTerminalsOfThreadsDeletedUnderIt(t *testing.T) {
	tests := []struct {
		name       string
		deletions  []event.Fact
		removed    string
		wantKilled []string
	}{
		{
			name:       "threads deleted under the folder lose their terminals",
			deletions:  []event.Fact{threadDeleted("t1", "wt"), threadDeleted("t2", "wt")},
			removed:    "wt",
			wantKilled: []string{"t1", "t2"},
		},
		{
			name:       "a thread deleted twice is killed once",
			deletions:  []event.Fact{threadDeleted("t1", "wt"), threadDeleted("t1", "wt")},
			removed:    "wt",
			wantKilled: []string{"t1"},
		},
		{
			name:      "threads deleted under another folder are left alone",
			deletions: []event.Fact{threadDeleted("t1", "other")},
			removed:   "wt",
		},
		{
			name:      "a thread deleted at Space level is left alone",
			deletions: []event.Fact{threadDeleted("t1", "")},
			removed:   "wt",
		},
		{
			name:      "a thread with no terminal session is not remembered",
			deletions: []event.Fact{threadDeleted("quiet", "wt")},
			removed:   "wt",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, treeOf())
			r.terminals.sessions = map[string][]string{"t1": {"a"}, "t2": {"b"}}
			deliverAll(t, r, tc.deletions)

			require.NoError(t, r.deliver(t, folderDeleted(tc.removed)))

			assert.Equal(t, tc.wantKilled, r.terminals.killed)
			assert.Contains(t, r.decorations.deleted, spaceID+"/folder/"+tc.removed)
		})
	}
}

func TestFolderDeletedKillsOnce(t *testing.T) {
	r := newRig(t, treeOf())
	r.terminals.sessions = map[string][]string{"t1": {"a"}}
	require.NoError(t, r.deliver(t, threadDeleted("t1", "wt")))

	require.NoError(t, r.deliver(t, folderDeleted("wt")))
	require.NoError(t, r.deliver(t, folderDeleted("wt")))

	assert.Equal(t, []string{"t1"}, r.terminals.killed)
}
