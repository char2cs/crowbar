package check

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func chainOf(
	t *testing.T,
) *catalog.Catalog {
	t.Helper()
	plan := func(context.Context, step.Env) (change.Plan, error) { return change.Plan{}, nil }
	cat, err := catalog.New(step.Step{Number: 1, Name: "bump", Phase: step.PreOpen, From: 0, To: 1, Plan: plan})
	require.NoError(t, err)
	return cat
}

func TestHome(t *testing.T) {
	tests := []struct {
		name       string
		files      map[string]string
		wantLayout int
		wantReason halt.Reason
	}{
		{name: "a home that was never opened", wantLayout: 0},
		{name: "a layout it knows", files: map[string]string{"LAYOUT": "1\n"}, wantLayout: 1},
		{name: "an unreadable layout", files: map[string]string{"LAYOUT": "abc"}, wantReason: halt.LayoutUnreadable},
		{name: "a newer layout", files: map[string]string{"LAYOUT": "2\n"}, wantLayout: 2, wantReason: halt.LayoutNewer},
		{name: "a corrupt ledger", files: map[string]string{"migrate/ledger.jsonl": "garbage\n"}, wantReason: halt.LedgerCorrupt},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			for rel, content := range tc.files {
				testutil.WriteFile(t, h, rel, content)
			}

			got := Home(h, chainOf(t))

			assert.Equal(t, tc.wantLayout, got.Layout)
			if tc.wantReason == "" {
				assert.Nil(t, got.Refusal)
				return
			}
			require.NotNil(t, got.Refusal)
			assert.Equal(t, tc.wantReason, got.Refusal.Reason)
			assert.NotEmpty(t, got.Refusal.Message)
		})
	}
}
