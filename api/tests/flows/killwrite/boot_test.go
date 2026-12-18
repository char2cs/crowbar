package killwrite_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon"
)

func TestRunBootMigration_SurvivesAKillAtEveryStep(t *testing.T) {
	t.Parallel()
	require.NoError(t, killwrite.RunBootMigration(t.Context(), testkit.Config(t), t.TempDir()))
}

func TestRunBootMigration_FlagsAKillThatLosesAStep(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, killwrite.RunBootMigration(t.Context(), testkit.Config(t, fakedaemon.FlagTorn), t.TempDir()), killwrite.ErrDiverged)
}
