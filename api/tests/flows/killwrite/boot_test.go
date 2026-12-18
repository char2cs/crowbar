package killwrite_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/behaviour"
)

func TestRunBootMigration_SurvivesAKillAtEveryStep(t *testing.T) {
	t.Parallel()
	require.NoError(t, killwrite.RunBootMigration(t.Context(), fakeConfig(t), t.TempDir()))
}

func TestRunBootMigration_FlagsAKillThatLosesAStep(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, killwrite.RunBootMigration(t.Context(), fakeConfig(t, behaviour.FlagTorn), t.TempDir()), killwrite.ErrDiverged)
}
