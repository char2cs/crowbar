package killwrite_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/point"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
)

func TestMain(m *testing.M) {
	os.Exit(testkit.Main(m))
}

func TestKillWrite_SurvivesAKillAtEveryCommit(t *testing.T) {
	if os.Getenv(world.EnvGate) == "" {
		t.Skipf("%s is set by the merge gate, which builds crowbar with testhooks", world.EnvGate)
	}
	config, err := world.ConfigFromEnv(os.Getenv)
	require.NoError(t, err)
	for _, point := range point.All(config) {
		t.Run(point.Name, func(t *testing.T) {
			t.Parallel()
			require.NoError(t, killwrite.Run(t.Context(), config, testkit.SocketDir(t), point))
		})
	}
	t.Run(killwrite.PointBootMigration, func(t *testing.T) {
		t.Parallel()
		require.NoError(t, killwrite.RunBootMigration(t.Context(), config, testkit.SocketDir(t)))
	})
}

func TestRun_KillsEveryCommitOfEveryPoint(t *testing.T) {
	for _, point := range point.All(testkit.Config(t)) {
		t.Run(point.Name, func(t *testing.T) {
			t.Parallel()
			require.NoError(t, testkit.RunPoint(t, point.Name))
		})
	}
}

func TestRun_FlagsAHookThatMissedACommit(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, testkit.RunPoint(t, point.DeleteSpace, fakedaemon.FlagTwice, fakedaemon.FlagSkipFirst), killwrite.ErrMissedKill)
}
