package history

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ident"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/view"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestHistory_CompletedAtSeesOnlyRunsThatEndedCompletedAtTheLayout(t *testing.T) {
	one, zero := 1, 0
	tests := []struct {
		name    string
		records []ledger.Record
		want    bool
	}{
		{name: "no run yet"},
		{name: "a run that failed", records: []ledger.Record{{Kind: ledger.KindRunEnd, Outcome: ledger.OutcomeFailed, To: &one}}},
		{name: "a run completed below the layout", records: []ledger.Record{{Kind: ledger.KindRunEnd, Outcome: ledger.OutcomeCompleted, To: &zero}}},
		{name: "a run completed at the layout", records: []ledger.Record{{Kind: ledger.KindRunEnd, Outcome: ledger.OutcomeCompleted, To: &one}}, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := New(testutil.FixtureHome(t), view.Of(tc.records))

			assert.Equal(t, tc.want, h.CompletedAt(1))
		})
	}
}

func TestHistory_NotesAndMarksAreTheOnesOfTheNamedStep(t *testing.T) {
	h := New(testutil.FixtureHome(t), view.Of([]ledger.Record{
		{Kind: ledger.KindCheckpoint, Step: 1, Name: "one", Key: "a", Counts: count.Counts{"n": 1}},
		{Kind: ledger.KindNote, Step: 1, Name: "one", Key: "k", Detail: "d"},
		{Kind: ledger.KindNote, Step: 2, Name: "two", Key: "other"},
	}))

	assert.Equal(t, count.Marks{"a": {"n": 1}}, h.Marks(ident.ID{Number: 1, Name: "one"}))
	assert.Equal(t, map[string]count.Note{"k": {Detail: "d"}}, h.Notes(ident.ID{Number: 1, Name: "one"}))
}

func TestHistory_BackupIsTheNewestOnDisk(t *testing.T) {
	home := testutil.FixtureHome(t)
	h := New(home, view.Of(nil))

	none, err := h.Backup()
	require.NoError(t, err)
	assert.Empty(t, none)

	testutil.WriteFile(t, home, "migrate/backups/20261016T010203.000000000Z.tar.gz", "older")
	testutil.WriteFile(t, home, "migrate/backups/20261017T010203.000000000Z.tar.gz", "newer")

	got, err := h.Backup()

	require.NoError(t, err)
	assert.Equal(t, home.MigrateDir()+"/backups/20261017T010203.000000000Z.tar.gz", got)
}

func TestHistory_ZeroValueKnowsNothing(t *testing.T) {
	var h History

	assert.False(t, h.CompletedAt(0))
	got, err := h.Backup()
	require.NoError(t, err)
	assert.Empty(t, got)
}
