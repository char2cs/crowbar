package owneronly_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/owneronly"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestScanHome_ListsOpenEntriesAndCheckoutsUnderProjects(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "cache/open.json", "{}")
	testutil.WriteFile(t, h, "projects/p1/app/main/worktree/README.md", "user")
	testutil.WriteFile(t, h, "elsewhere/.git/HEAD", "ref")
	chmod(t, h.Root(), "cache/open.json", 0o644)
	root, err := os.OpenRoot(h.Root())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, root.Close()) })

	scan, err := owneronly.ScanHome(root, &owneronly.HomeWalk{})

	require.NoError(t, err)
	var open []string
	for _, entry := range scan.Open {
		open = append(open, entry.Rel)
	}
	assert.Contains(t, open, "cache/open.json")
	assert.Equal(t, []string{"projects/p1/app/main/worktree"}, scan.Checkouts)
}
