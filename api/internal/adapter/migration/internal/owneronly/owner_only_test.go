package owneronly_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/session"
	"github.com/char2cs/crowbar/api/tests/migration/viewhome"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
)

func mode(
	t *testing.T,
	root string,
	rel string,
) os.FileMode {
	t.Helper()
	info, err := os.Lstat(filepath.Join(root, rel))
	require.NoError(t, err)
	return info.Mode().Perm()
}

func chmod(
	t *testing.T,
	root string,
	rel string,
	m os.FileMode,
) {
	t.Helper()
	require.NoError(t, os.Chmod(filepath.Join(root, rel), m))
}

func TestOwnerOnly_NarrowsWhatAnOlderBuildLeftOpenButNotTheWayToACheckout(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	h := testutil.FixtureHome(t)
	root := h.Root()
	testutil.WriteFile(t, h, "model-manifest-cache/m.json", "{}")
	testutil.WriteFile(t, h, "projects/p1/acme-app/main/worktree/README.md", "user")
	testutil.WriteFile(t, h, "projects/p1/acme-app/main/chats/c1/state.json", "{}")
	chmod(t, root, "model-manifest-cache/m.json", 0o644)
	chmod(t, root, "model-manifest-cache", 0o750)
	chmod(t, root, "projects/p1/acme-app/main/worktree/README.md", 0o644)
	chmod(t, root, "projects/p1/acme-app/main/chats/c1/state.json", 0o644)
	opened := []string{
		".",
		"projects",
		"projects/p1",
		"projects/p1/acme-app",
		"projects/p1/acme-app/main",
		"projects/p1/acme-app/main/worktree",
		"projects/p1/acme-app/main/chats",
		"projects/p1/acme-app/main/chats/c1",
	}
	for _, dir := range opened {
		chmod(t, root, dir, 0o755)
	}

	FinishLegacy(t, viewhome.BootLegacy(t, h))

	assert.Equal(t, os.FileMode(0o600), mode(t, root, "model-manifest-cache/m.json"))
	assert.Equal(t, os.FileMode(0o700), mode(t, root, "model-manifest-cache"))
	for _, dir := range opened[:5] {
		assert.Equal(t, os.FileMode(0o755), mode(t, root, dir), "the way to a checkout is left as it was: %s", dir)
	}
	assert.Equal(t, os.FileMode(0o755), mode(t, root, "projects/p1/acme-app/main/worktree"), "a checkout is git's")
	assert.Equal(t, os.FileMode(0o644), mode(t, root, "projects/p1/acme-app/main/worktree/README.md"))
	assert.Equal(t, os.FileMode(0o700), mode(t, root, "projects/p1/acme-app/main/chats"), "chat state is Crowbar's")
	assert.Equal(t, os.FileMode(0o600), mode(t, root, "projects/p1/acme-app/main/chats/c1/state.json"))
	assert.Equal(t, []migratetally.Counts{{"narrowed": 5}}, migratetest.Applied(t, h)[catalog.OwnerOnly])
}

func TestOwnerOnly_LeavesWhatItCannotReachAndStillBoots(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	h := testutil.FixtureHome(t)
	root := h.Root()
	testutil.WriteFile(t, h, "model-manifest-cache/m.json", "{}")
	testutil.WriteFile(t, h, "model-manifest-cache/locked/inner.json", "{}")
	chmod(t, root, "model-manifest-cache/m.json", 0o644)
	chmod(t, root, "model-manifest-cache/locked", 0o000)
	t.Cleanup(func() { chmod(t, root, "model-manifest-cache/locked", 0o700) })

	sess := viewhome.BootLegacy(t, h)
	require.Nil(t, sess.Halt(), "a directory Crowbar cannot read must not stop the boot")
	FinishLegacy(t, sess)

	assert.Equal(t, os.FileMode(0o600), mode(t, root, "model-manifest-cache/m.json"))
	assert.Equal(t, []migratetally.Counts{{"narrowed": 1, "unreachable": 1}}, migratetest.Applied(t, h)[catalog.OwnerOnly])
}

func TestOwnerOnly_HasNothingToDoOnAHomeThatIsOwnerOnly(t *testing.T) {
	h := testutil.FixtureHome(t)

	FinishLegacy(t, viewhome.BootLegacy(t, h))

	assert.Equal(t, []migratetally.Counts{{"narrowed": 0}}, migratetest.Applied(t, h)[catalog.OwnerOnly])
}

func FinishLegacy(
	t *testing.T,
	sess *session.Session,
) {
	t.Helper()
	noop := apply.Routine{Apply: catalog.RecordLayout}
	impls := apply.Routines{}
	for _, number := range catalog.ImportSteps() {
		impls[number] = noop
	}
	require.NoError(t, sess.RunPostOpen(context.Background(), impls))
	require.NoError(t, sess.Close())
}
