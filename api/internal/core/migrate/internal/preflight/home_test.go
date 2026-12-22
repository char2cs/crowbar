package preflight

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/catalog"
	"github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func chainOf(
	t *testing.T,
) *catalog.Catalog {
	t.Helper()
	cat, err := catalog.New(step.Step{Number: 1, Name: "bump", Phase: step.PreOpen, From: 0, To: 1, Plan: planned{}.Plan})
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
			h := homeWith(t, tc.files)

			got := Home(h, chainOf(t))

			assert.Equal(t, tc.wantLayout, got.Layout)
			assertRefusal(t, tc.wantReason, got.Refusal)
		})
	}
}

func homeWith(
	t *testing.T,
	files map[string]string,
) home.Home {
	t.Helper()
	h := testutil.FixtureHome(t)
	for rel, content := range files {
		testutil.WriteFile(t, h, rel, content)
	}
	return h
}

func assertRefusal(
	t *testing.T,
	want halt.Reason,
	got *Refusal,
) {
	t.Helper()
	if want == "" {
		assert.Nil(t, got)
		return
	}
	require.NotNil(t, got)
	assert.Equal(t, want, got.Reason)
	assert.NotEmpty(t, got.Message)
}
