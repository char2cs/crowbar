package check

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/option"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/view"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestPending(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/a.db", "abc")
	rewrite := func(context.Context, step.Env) (change.Plan, error) { return change.Plan{RewritesState: true}, nil }
	pending := []step.Step{stepPlanning(1, rewrite)}
	opts := option.Options{FreeBytes: diskOf(1 << 40)}

	t.Run("plans and the backup due", func(t *testing.T) {
		plans, due, err := Pending(context.Background(), step.Env{Home: h}, pending, view.Of(nil), opts)

		require.NoError(t, err)
		assert.Equal(t, []change.Plan{{RewritesState: true}}, plans)
		assert.True(t, due.Copy)
	})

	t.Run("a failing plan stops before the backup is weighed", func(t *testing.T) {
		boom := errors.New("boom")
		failing := []step.Step{stepPlanning(1, func(context.Context, step.Env) (change.Plan, error) { return change.Plan{}, boom })}

		plans, due, err := Pending(context.Background(), step.Env{Home: h}, failing, view.Of(nil), opts)

		require.ErrorIs(t, err, boom)
		assert.Nil(t, plans)
		assert.Equal(t, Due{}, due)
	})
}
