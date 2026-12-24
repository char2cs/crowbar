package killwrite_test

import (
	"os"
	"slices"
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
			reached, err := killwrite.Run(t.Context(), config, flowskit.ShortDir(t), site)
			t.Logf("point %q reached %d commits", site.Name, reached)
			require.NoError(t, err)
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

func TestRun_TreatsAKillAfterASurvivalAsOneMoreKillPoint(t *testing.T) {
	tests := []struct {
		name    string
		flags   []string
		reached int
		wantErr error
	}{
		{name: "it survives its restart", flags: []string{serving.Twice, serving.SkipFirst}, reached: 2},
		{name: "its restart checks run", flags: []string{serving.Torn, serving.SkipFirst}, reached: 0, wantErr: point.ErrHalfDeleted},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			config := testkit.Config(t, tc.flags...)

			reached, err := killwrite.Run(t.Context(), config, t.TempDir(), deleteSpacePoint(t, config))

			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.reached, reached)
		})
	}
}

func deleteSpacePoint(
	t *testing.T,
	config world.Config,
) world.Point {
	t.Helper()
	sites := point.All(config)
	found := slices.IndexFunc(sites, func(site world.Point) bool { return site.Name == point.DeleteSpace })
	require.GreaterOrEqual(t, found, 0)
	return sites[found]
}

func TestRun_FlagsAWriteThatWasNeverReached(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, testkit.RunPoint(t, point.BranchOut, serving.Deaf), killwrite.ErrNeverApplied)
}
