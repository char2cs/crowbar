package migration

import (
	"context"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
)

func TestPreOpen_DropsTheRetiredTable(t *testing.T) {
	h := testutil.FixtureHome(t)
	execViewDB(t, h, "CREATE TABLE workspace_paths (id TEXT PRIMARY KEY, path TEXT)")

	finishLegacy(t, bootLegacy(t, h))

	assert.False(t, viewDBHasTable(t, h, "workspace_paths"))
	before := testutil.TreeSnapshot(t, h)
	finishLegacy(t, bootLegacy(t, h))
	assert.Equal(t, before, testutil.TreeSnapshot(t, h), "a second boot has nothing to do")
	assert.Len(t, migratetest.Applied(t, h)[StepWorkspacePathsTable], 1)
}

func TestPreOpen_NeverCreatesAViewDB(t *testing.T) {
	h := testutil.FixtureHome(t)

	finishLegacy(t, bootLegacy(t, h))

	assert.NoFileExists(t, viewDBPath(h))
}

func TestPreOpen_CorruptViewDBHaltsNamingTheStep(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/view.db", "this is not a sqlite database, not even a little")

	sess, err := legacyBegin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })
	err = sess.RunPreOpen(context.Background(), preOpenImpls())

	var halt *migrate.Halt
	require.ErrorAs(t, err, &halt)
	require.NotNil(t, halt.Step)
	assert.Equal(t, "workspace-paths-table", halt.Step.Name)
	assert.Same(t, halt, sess.Halt(), "the session stays live, holding the home")
}

func TestVerify_FailsWhileTheRetiredTableRemains(t *testing.T) {
	h := testutil.FixtureHome(t)
	verify := preOpenImpls()[StepWorkspacePathsTable].Verify
	env := migrate.Env{Home: h}
	require.NoError(t, verify(context.Background(), env), "no view.db has no table to leave")
	execViewDB(t, h, "CREATE TABLE workspace_paths (id TEXT)")

	err := verify(context.Background(), env)

	require.ErrorContains(t, err, "workspace_paths")
}

func TestPlanWorkspacePaths_AViewDBThatCannotBeExaminedFailsThePlan(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("windows reports a path through a file as not found")
	}
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state", "")

	_, err := planWorkspacePaths(context.Background(), migrate.Env{Home: h})

	require.Error(t, err)
}

func TestDropRetiredTable_DropsItAndToleratesItsAbsence(t *testing.T) {
	db, err := storesqlite.OpenDB(":memory:")
	require.NoError(t, err)
	require.NoError(t, db.Exec("CREATE TABLE workspace_paths (id TEXT)").Error)

	require.NoError(t, dropRetiredTable(context.Background(), db, "workspace_paths"))
	require.NoError(t, dropRetiredTable(context.Background(), db, "workspace_paths"))
	assert.False(t, db.Migrator().HasTable("workspace_paths"))
}
