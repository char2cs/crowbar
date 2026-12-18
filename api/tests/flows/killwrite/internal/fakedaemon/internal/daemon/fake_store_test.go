package daemon

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/behaviour"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/internal/world"
)

func TestFakeStore_CommitPersistsAcrossLoads(t *testing.T) {
	d := newDaemon(t)
	d.Store.state.Spaces = []*world.FakeSpace{{ID: "space-1"}}
	require.NoError(t, d.Store.commit())

	reloaded, err := LoadStore(behaviour.FakeBehaviour{})

	require.NoError(t, err)
	require.Equal(t, "space-1", reloaded.state.Spaces[0].ID)
}

func TestLoadStore_RejectsACorruptFile(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile(fakeStateFile, []byte("{"), fakeStateMode))

	_, err := LoadStore(behaviour.FakeBehaviour{})

	require.Error(t, err)
}

func TestFakeStore_MigrateBootCompletesEveryStep(t *testing.T) {
	d := newDaemon(t)

	require.NoError(t, d.Store.MigrateBoot())

	require.Equal(t, fakeBootSteps, d.Store.state.Migrated)
	require.Len(t, d.Store.state.Spaces, fakeBootSteps)
}

func TestFakeStore_MigrateBootResumesAfterPartialProgress(t *testing.T) {
	d := newDaemon(t)
	d.Store.state.Migrated = 1
	d.Store.state.Spaces = []*world.FakeSpace{{ID: "space-1"}}

	require.NoError(t, d.Store.MigrateBoot())

	require.Len(t, d.Store.state.Spaces, fakeBootSteps)
}

func TestFakeStore_MigrateBootRejectsABadExitStep(t *testing.T) {
	t.Setenv("CROWBAR_TESTHOOKS_EXIT_AT", "soon")

	require.Error(t, newDaemon(t).Store.MigrateBoot())
}
