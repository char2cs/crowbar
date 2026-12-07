package migration

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
)

func TestRemoveMarker_TakesTheMarkerAndTheDirItEmptied(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/upgrades/chat-types", "")

	require.NoError(t, removeMarker(h, "chat-types"))

	assert.NoDirExists(t, filepath.Join(h.State(), "upgrades"))
	assert.DirExists(t, h.State())
}

func TestRemoveMarker_LeavesTheOtherMarkers(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/upgrades/chat-types", "")
	testutil.WriteFile(t, h, "state/upgrades/hook-deliveries", "")

	require.NoError(t, removeMarker(h, "chat-types"))

	assert.Equal(t, []string{"state/upgrades/hook-deliveries 0"}, testutil.TreeSnapshot(t, h))
}

func TestRemoveMarker_AbsentIsNothingToDo(t *testing.T) {
	h := testutil.FixtureHome(t)

	require.NoError(t, removeMarker(h, "chat-types"))

	present, err := markerPresent(h, "chat-types")
	require.NoError(t, err)
	assert.False(t, present)
	assert.Empty(t, testutil.TreeSnapshot(t, h))
}

func TestAdopting_AMarkedStepIsAdoptedNotRun(t *testing.T) {
	h := testutil.FixtureHome(t)
	execViewDB(t, h, "CREATE TABLE workspace_paths (id TEXT)")
	testutil.WriteFile(t, h, "state/upgrades/workspace-paths-table", "")

	finishLegacy(t, bootLegacy(t, h))

	assert.True(t, viewDBHasTable(t, h, "workspace_paths"), "the old daemon's word is taken")
	assert.NoDirExists(t, filepath.Join(h.State(), "upgrades"))
	assert.Equal(t, []migrate.Counts{{"adopted": 1}}, migratetest.Applied(t, h)[StepWorkspacePathsTable])
}

func TestAdopting_AnAdoptionOutlivesItsMarker(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	h := testutil.FixtureHome(t)
	execViewDB(t, h, "CREATE TABLE workspace_paths (id TEXT)")
	testutil.WriteFile(t, h, "state/upgrades/workspace-paths-table", "")
	upgrades := filepath.Join(h.State(), "upgrades")
	require.NoError(t, os.Chmod(upgrades, 0o500))
	t.Cleanup(func() {
		if err := os.Chmod(upgrades, 0o700); err != nil {
			require.ErrorIs(t, err, fs.ErrNotExist)
		}
	})

	sess, err := legacyBegin(t.Context(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	var halt *migrate.Halt
	require.ErrorAs(t, sess.RunPreOpen(t.Context(), preOpenImpls()), &halt)
	require.NoError(t, sess.Close())
	require.NoError(t, os.Chmod(upgrades, 0o700))
	require.NoError(t, os.Remove(filepath.Join(upgrades, "workspace-paths-table")))

	finishLegacy(t, bootLegacy(t, h))

	assert.True(t, viewDBHasTable(t, h, "workspace_paths"))
	assert.Equal(t, []migrate.Counts{{"adopted": 1}}, migratetest.Applied(t, h)[StepWorkspacePathsTable])
}

func TestAdopting_AnUnexaminableMarkerFailsTheStepWithoutRunningIt(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("windows reports a path through a file as not found")
	}
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/upgrades", "")
	ran := false
	impl := Adopting(StepChatTypes, migrate.Impl{
		Apply: func(
			context.Context,
			migrate.Env,
			*migrate.Checkpoints,
		) (
			migrate.Counts,
			error,
		) {
			ran = true
			return nil, nil
		},
	})

	_, err := impl.Apply(context.Background(), migrate.Env{Home: h}, nil)

	require.Error(t, err)
	require.NotErrorIs(t, err, fs.ErrNotExist)
	assert.False(t, ran)
}
