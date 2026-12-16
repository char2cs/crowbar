package killwrite_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
)

func TestKillWrite_SurvivesAKillAtEveryCommit(t *testing.T) {
	config, err := killwrite.ConfigFromEnv(os.Getenv)
	if err != nil {
		t.Skipf("the kill-at-every-write suite drives a built crowbar: %v", err)
	}
	for _, point := range killwrite.Points(config) {
		t.Run(point.Name, func(t *testing.T) {
			require.NoError(t, killwrite.Run(t.Context(), config, t.TempDir(), point))
		})
	}
}

func TestRun_KillsEveryCommitOfEveryPoint(t *testing.T) {
	for _, point := range killwrite.Points(fakeConfig(t)) {
		t.Run(point.Name, func(t *testing.T) {
			t.Parallel()
			require.NoError(t, runPoint(t, point.Name))
		})
	}
}

func TestRun_FlagsAHookThatMissedACommit(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, runPoint(t, killwrite.PointDeleteSpace, "twice", "skip1"), killwrite.ErrMissedKill)
}
