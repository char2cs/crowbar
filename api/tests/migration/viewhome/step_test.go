package viewhome_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/tests/migration/viewhome"
)

func TestRunSteps_SkipsEveryStepNotAskedFor(t *testing.T) {
	require.NoError(t, viewhome.RunSteps(t, testutil.FixtureHome(t), apply.Routines{}))

	counts, err := viewhome.SkipStep(t.Context(), migratestep.Env{}, nil)
	require.NoError(t, err)
	assert.Empty(t, counts)
}
