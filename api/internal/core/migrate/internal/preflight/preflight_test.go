package preflight

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/outcome"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestPending(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/a.db", "abc")
	pending := []step.Step{stepPlanning(1, planned{plan: change.Plan{RewritesState: true}})}
	opts := apply.Options{FreeBytes: diskOf(1 << 40)}

	t.Run("plans and the backup due", func(t *testing.T) {
		plans, due, err := Pending(context.Background(), step.Env{Home: h}, pending, outcome.Of(nil), opts)

		require.NoError(t, err)
		assert.Equal(t, []change.Plan{{RewritesState: true}}, plans)
		assert.True(t, due.Copy)
	})

	t.Run("a failing plan stops before the backup is weighed", func(t *testing.T) {
		boom := errors.New("boom")
		failing := []step.Step{stepPlanning(1, planned{err: boom})}

		plans, due, err := Pending(context.Background(), step.Env{Home: h}, failing, outcome.Of(nil), opts)

		require.ErrorIs(t, err, boom)
		assert.Nil(t, plans)
		assert.Equal(t, Due{}, due)
	})
}
