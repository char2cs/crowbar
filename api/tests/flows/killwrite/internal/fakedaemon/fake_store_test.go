package fakedaemon

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFakeStore_CommitPersistsAcrossLoads(t *testing.T) {
	d := newDaemon(t)
	d.store.state.Spaces = []*fakeSpace{{ID: "space-1"}}
	require.NoError(t, d.store.commit())

	reloaded, err := loadStore(fakeBehaviour{})

	require.NoError(t, err)
	require.Equal(t, "space-1", reloaded.state.Spaces[0].ID)
}

func TestLoadStore_RejectsACorruptFile(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile(fakeStateFile, []byte("{"), fakeStateMode))

	_, err := loadStore(fakeBehaviour{})

	require.Error(t, err)
}

func TestFakeStore_MigrateBootCompletesEveryStep(t *testing.T) {
	d := newDaemon(t)

	require.NoError(t, d.store.migrateBoot())

	require.Equal(t, fakeBootSteps, d.store.state.Migrated)
	require.Len(t, d.store.state.Spaces, fakeBootSteps)
}

func TestFakeStore_MigrateBootResumesAfterPartialProgress(t *testing.T) {
	d := newDaemon(t)
	d.store.state.Migrated = 1
	d.store.state.Spaces = []*fakeSpace{{ID: "space-1"}}

	require.NoError(t, d.store.migrateBoot())

	require.Len(t, d.store.state.Spaces, fakeBootSteps)
}

func TestFakeStore_MigrateBootRejectsABadExitStep(t *testing.T) {
	t.Setenv("CROWBAR_TESTHOOKS_EXIT_AT", "soon")

	require.Error(t, newDaemon(t).store.migrateBoot())
}
