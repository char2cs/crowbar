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

func TestSteps_BackUpTheFilesTheyRewrite(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.ExecViewDB(t, h, "CREATE TABLE t (id TEXT)")
	cases := map[string]struct {
		contains string
		expect   assert.ComparisonAssertionFunc
	}{
		"spaces":      {"shell/settings.json", assert.Contains},
		"thread-data": {"chats/*/relay", assert.Contains},
		"folders":     {"shell/settings.json", assert.NotContains},
	}
	byName := map[string]migratestep.Step{}
	for _, s := range catalog.Steps(nil, nil, nil, nil) {
		byName[s.Name] = s
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			plan, err := byName[name].Plan(t.Context(), migratestep.Env{Home: h})
			require.NoError(t, err)
			tc.expect(t, plan.BacksUp, tc.contains)
		})
	}
}
