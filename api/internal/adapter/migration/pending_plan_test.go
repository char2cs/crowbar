package migration_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestPendingImpl_WritesTheHiddenFoldersBesideTheirOperations(t *testing.T) {
	written := writePending(t, testutil.FixtureHome(t))

	assert.Contains(t, written.folders, "r1")
	assert.Contains(t, written.folders, "t1")
	assert.Equal(t, "git", written.folders["t1"].Owner().String())
	assert.Equal(t, "p2/git", written.allocations[written.folders["t1"].Path])
	assert.Len(t, written.allocations, 1)
	assert.Empty(t, written.threads)
}

func TestPendingImpl_WritesNoFolderForWhatIsNotDeletedByDiscard(t *testing.T) {
	written := writePending(t, testutil.FixtureHome(t))

	tests := []struct {
		name string
		id   string
	}{
		{"a tombstone with no worktree", "t2"},
		{"a provisioned tombstone with no path", "t3"},
		{"a live worktree", "w1"},
		{"a live repo", "r2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotContains(t, written.folders, tt.id)
		})
	}
}
