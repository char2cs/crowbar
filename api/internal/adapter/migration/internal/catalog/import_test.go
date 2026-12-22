package catalog_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/core/home"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestSteps_ImportStepsPlanOnlyWithAViewDB(t *testing.T) {
	imports := map[int]bool{}
	for _, n := range catalog.ImportSteps() {
		imports[n] = true
	}
	var steps []migratestep.Step
	for _, s := range catalog.Steps(nil, nil, nil, nil) {
		if imports[s.Number] {
			steps = append(steps, s)
		}
	}
	require.Len(t, steps, len(imports))

	cases := map[string]struct {
		seed     func(*testing.T, home.Home)
		rewrites assert.BoolAssertionFunc
	}{
		"no view db":   {untouched, assert.False},
		"with view db": {withViewDB, assert.True},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			tc.seed(t, h)
			assertPostOpenPlans(t, h, steps, tc.rewrites)
		})
	}
}

func untouched(
	*testing.T,
	home.Home,
) {
}

func withViewDB(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	fixture.ExecViewDB(t, h, "CREATE TABLE t (id TEXT)")
}

func assertPostOpenPlans(
	t *testing.T,
	h home.Home,
	steps []migratestep.Step,
	rewrites assert.BoolAssertionFunc,
) {
	t.Helper()
	for _, s := range steps {
		if s.Name == "split-view-db" {
			continue
		}
		plan, err := s.Plan(t.Context(), migratestep.Env{Home: h})
		require.NoError(t, err)
		rewrites(t, plan.RewritesState, s.Name)
		assert.Equal(t, migratestep.PostOpen, s.Phase)
	}
}
