package persist_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/flags"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/model"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/persist"
)

func freshStore(
	t *testing.T,
) *persist.Store {
	t.Helper()
	t.Chdir(t.TempDir())
	store, err := persist.Load(flags.Set{})
	require.NoError(t, err)
	return store
}

func TestStore_CommitPersistsAcrossLoads(t *testing.T) {
	store := freshStore(t)
	store.State.Spaces = []*model.Space{{ID: "space-1"}}
	require.NoError(t, store.Commit())

	reloaded, err := persist.Load(flags.Set{})

	require.NoError(t, err)
	require.Equal(t, "space-1", reloaded.State.Spaces[0].ID)
}

func TestLoad_RejectsACorruptFile(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile("daemon.json", []byte("{"), 0o600))

	_, err := persist.Load(flags.Set{})

	require.Error(t, err)
}

func TestStore_MigrateBootCompletesEveryStep(t *testing.T) {
	store := freshStore(t)

	require.NoError(t, store.MigrateBoot())

	require.Equal(t, persist.BootSteps, store.State.Migrated)
	require.Len(t, store.State.Spaces, persist.BootSteps)
}

func TestStore_MigrateBootResumesAfterPartialProgress(t *testing.T) {
	store := freshStore(t)
	store.State.Migrated = 1
	store.State.Spaces = []*model.Space{{ID: "space-1"}}

	require.NoError(t, store.MigrateBoot())

	require.Len(t, store.State.Spaces, persist.BootSteps)
}

func TestStore_MigrateBootRejectsABadExitStep(t *testing.T) {
	t.Setenv("CROWBAR_TESTHOOKS_EXIT_AT", "soon")

	require.Error(t, freshStore(t).MigrateBoot())
}
