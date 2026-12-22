package corpus_test

import (
	"os"
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"

	"github.com/stretchr/testify/require"
)

func TestWorkspacesCarryTheirShapes(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
	workspaces := probe.StateFile(home, "store", "workspace.db")
	data := "CAST(data AS TEXT)"
	cases := []struct {
		name  string
		query string
		want  int
	}{
		{"tombstones", "SELECT COUNT(*) FROM read_workspaces WHERE json_extract(" + data + ", '$.status') = 'deleted'", counts.Tombstones},
		{"held placeholders", "SELECT COUNT(*) FROM read_workspaces WHERE json_extract(" + data + ", '$.provisioning') = 'placeholder' AND json_extract(" + data + ", '$.heldByPath') IS NOT NULL", counts.HeldPlaceholders},
		{"unheld placeholders", "SELECT COUNT(*) FROM read_workspaces WHERE json_extract(" + data + ", '$.provisioning') = 'placeholder' AND json_extract(" + data + ", '$.heldByPath') IS NULL AND json_extract(" + data + ", '$.status') IS NOT 'deleted'", counts.UnheldPlaceholders},
		{"lock overrides", "SELECT COUNT(*) FROM read_workspaces WHERE json_extract(" + data + ", '$.lockOverride') IS NOT NULL", 2},
		{"merge strategies", "SELECT COUNT(*) FROM read_workspaces WHERE json_extract(" + data + ", '$.mergeStrategy') IN ('squash', 'rebase')", 2},
		{"default checkouts", "SELECT COUNT(*) FROM read_workspaces WHERE json_extract(" + data + ", '$.isDefault') = 1 AND json_extract(" + data + ", '$.kind') = 'git'", counts.DefaultCheckouts},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, probe.Count(t, workspaces, tc.query))
		})
	}
}

func TestDetachedWorktreePathIsAbsentOnDisk(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
	paths := probe.Texts(t, probe.StateFile(home, "store", "workspace.db"),
		"SELECT json_extract(CAST(data AS TEXT), '$.worktreePath') FROM read_workspaces WHERE json_extract(CAST(data AS TEXT), '$.provisioning') = 'provisioned' AND json_extract(CAST(data AS TEXT), '$.status') IS NOT 'deleted'")
	var missing int
	for _, path := range paths {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			missing++
		}
	}
	require.Equal(t, counts.Detached, missing)
}

func TestTombstoneKeepsItsCreationAndDeletionEvents(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
	deletions := 0
	for _, event := range probe.StoredEvents(t, probe.StateFile(home, "events", "workspace.db")) {
		if event.Version == 2 {
			deletions++
		}
	}
	require.Equal(t, counts.Tombstones, deletions)
}
