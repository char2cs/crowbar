package catalog_test

import (
	"testing"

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
		withDB bool
		want   bool
	}{
		"no view db":   {false, false},
		"with view db": {true, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			if tc.withDB {
				fixture.ExecViewDB(t, h, "CREATE TABLE t (id TEXT)")
			}
			for _, s := range steps {
				if s.Name == "split-view-db" {
					continue
				}
				plan, err := s.Plan(t.Context(), migratestep.Env{Home: h})
				require.NoError(t, err)
				assert.Equal(t, tc.want, plan.RewritesState, s.Name)
				assert.Equal(t, migratestep.PostOpen, s.Phase)
			}
		})
	}
}
