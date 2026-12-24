package killwrite_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	flowskit "github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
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
	for _, site := range point.All(config) {
		t.Run(site.Name, func(t *testing.T) {
			t.Parallel()
			require.NoError(t, killwrite.Run(t.Context(), config, flowskit.ShortDir(t), site))
		})
	}
	t.Run(killwrite.PointBootMigration, func(t *testing.T) {
		t.Parallel()
		require.NoError(t, killwrite.RunBootMigration(t.Context(), config, flowskit.ShortDir(t)))
	})
}

func TestRun_KillsEveryCommitOfEveryPoint(t *testing.T) {
	for _, site := range point.All(testkit.Config(t)) {
		t.Run(site.Name, func(t *testing.T) {
			t.Parallel()
			require.NoError(t, testkit.RunPoint(t, site.Name))
		})
	}
}

func TestRun_FlagsAHookThatMissedACommit(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, testkit.RunPoint(t, point.DeleteSpace, serving.Twice, serving.SkipFirst), killwrite.ErrMissedKill)
}

func TestRun_FlagsAWriteThatWasNeverReached(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, testkit.RunPoint(t, point.BranchOut, serving.Deaf), killwrite.ErrNeverApplied)
}
