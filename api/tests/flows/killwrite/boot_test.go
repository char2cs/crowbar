package killwrite_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
)

func TestRunBootMigration_SurvivesAKillAtEveryStep(t *testing.T) {
	t.Parallel()
	require.NoError(t, killwrite.RunBootMigration(t.Context(), testkit.Config(t), t.TempDir()))
}

func TestRunBootMigration_SurvivesAKillAfterTheEngineIsReady(t *testing.T) {
	t.Parallel()
	require.NoError(t, killwrite.RunBootMigration(t.Context(), testkit.Config(t, serving.Later), t.TempDir()))
}

func TestRunBootMigration_FlagsAKillThatLosesAStep(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, killwrite.RunBootMigration(t.Context(), testkit.Config(t, serving.Torn), t.TempDir()), killwrite.ErrDiverged)
}
