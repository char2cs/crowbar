package checkpoint

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ident"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func epoch() time.Time {
	return time.Date(2026, time.October, 17, 9, 0, 0, 0, time.UTC)
}

func fixedClock() time.Time {
	return epoch()
}

func ledgerPath(
	tb testing.TB,
) string {
	tb.Helper()
	return filepath.Join(testutil.FixtureHome(tb).MigrateDir(), "ledger.jsonl")
}

func TestCheckpoints_MarkIsDurableAndDoneSurvivesReopen(t *testing.T) {
	path := ledgerPath(t)
	step := ident.ID{Number: 2, Name: "b"}
	l, err := ledger.Open(path)
	require.NoError(t, err)
	cp := New(l, "r1", step, fixedClock)
	assert.False(t, cp.Done("a"))

	require.NoError(t, cp.Mark("a", count.Counts{"files": 2}))

	assert.True(t, cp.Done("a"))
	onDisk, err := ledger.Read(path)
	require.NoError(t, err)
	assert.Equal(t, []ledger.Record{{
		V: 1, Kind: "checkpoint", At: epoch(), Run: "r1",
		Step: 2, Name: "b", Key: "a", Counts: count.Counts{"files": 2},
	}}, onDisk, "the checkpoint is on disk before Mark returns")
	require.NoError(t, l.Close())

	reopened, err := ledger.Open(path)
	require.NoError(t, err)
	next := New(reopened, "r2", step, fixedClock)

	assert.True(t, next.Done("a"))
	assert.False(t, next.Done("b"))
	assert.Equal(t, count.Counts{"files": 2}, next.Total())

	require.NoError(t, next.Mark("b", count.Counts{"files": 1, "bytes": 4}))
	assert.Equal(t, count.Counts{"files": 3, "bytes": 4}, next.Total(), "total spans every attempt")
	assert.False(t, New(reopened, "r2", ident.ID{Number: 3, Name: "c"}, fixedClock).Done("a"),
		"another step's checkpoints are not this step's")
	require.NoError(t, reopened.Close())
}

func TestCheckpoints_ARenamedOrRenumberedStepStartsFresh(t *testing.T) {
	l, err := ledger.Open(ledgerPath(t))
	require.NoError(t, err)
	first := New(l, "r1", ident.ID{Number: 2, Name: "b"}, fixedClock)
	require.NoError(t, first.Mark("a", count.Counts{"files": 2}))

	assert.False(t, New(l, "r2", ident.ID{Number: 2, Name: "renamed"}, fixedClock).Done("a"))
	assert.False(t, New(l, "r2", ident.ID{Number: 3, Name: "b"}, fixedClock).Done("a"))
	assert.True(t, New(l, "r2", ident.ID{Number: 2, Name: "b"}, fixedClock).Done("a"))
	require.NoError(t, l.Close())
}

func TestCheckpoints_MarkCopiesItsCounts(t *testing.T) {
	l, err := ledger.Open(ledgerPath(t))
	require.NoError(t, err)
	cp := New(l, "r1", ident.ID{Number: 1, Name: "a"}, fixedClock)
	counts := count.Counts{"files": 1}

	require.NoError(t, cp.Mark("k", counts))
	counts["files"] = 99

	assert.Equal(t, count.Counts{"files": 1}, cp.Total())
	assert.Equal(t, count.Counts{"files": 1}, l.Records()[0].Counts)
	require.NoError(t, l.Close())
}

func TestCheckpoints_FailedMarkLeavesTheKeyUndone(t *testing.T) {
	l, err := ledger.Open(ledgerPath(t))
	require.NoError(t, err)
	cp := New(l, "r1", ident.ID{Number: 1, Name: "a"}, fixedClock)
	require.NoError(t, l.Close())

	require.Error(t, cp.Mark("k", count.Counts{"files": 1}))

	assert.False(t, cp.Done("k"), "a checkpoint that never reached disk must not read as done")
	assert.Empty(t, cp.Total())
}

func TestCheckpoints_KeysMarkedBeforeTheStepLastCompletedAreSettled(t *testing.T) {
	l, err := ledger.Open(ledgerPath(t))
	require.NoError(t, err)
	step := ident.ID{Number: 2, Name: "b"}
	require.NoError(t, New(l, "r1", step, fixedClock).Mark("old", nil))
	require.NoError(t, l.Append(ledger.Record{Kind: ledger.KindStepDone, Run: "r1", Step: 2, Name: "b", Outcome: ledger.OutcomeApplied}))
	require.NoError(t, New(l, "r2", step, fixedClock).Mark("new", nil))

	cp := New(l, "r3", step, fixedClock)

	assert.True(t, cp.Settled("old"))
	assert.False(t, cp.Settled("new"))
	assert.False(t, cp.Settled("never"))
	require.NoError(t, l.Close())
}

func TestCheckpoints_ANoteIsReadBackWithoutMarkingItsKey(t *testing.T) {
	path := ledgerPath(t)
	l, err := ledger.Open(path)
	require.NoError(t, err)
	cp := New(l, "r1", ident.ID{Number: 2, Name: "b"}, fixedClock)

	require.NoError(t, cp.Note("k", count.Note{Detail: "first", Counts: count.Counts{"n": 1}}))
	require.NoError(t, cp.Note("k", count.Note{Detail: "second", Counts: count.Counts{"n": 2}}))
	require.NoError(t, l.Close())

	reopened, err := ledger.Open(path)
	require.NoError(t, err)
	next := New(reopened, "r2", ident.ID{Number: 2, Name: "b"}, fixedClock)
	got, ok := next.Noted("k")
	assert.True(t, ok)
	assert.Equal(t, count.Note{Detail: "second", Counts: count.Counts{"n": 2}}, got)
	assert.False(t, next.Done("k"), "a note is not a checkpoint")
	assert.Empty(t, next.Total(), "nor does it count toward the step")
	require.NoError(t, reopened.Close())
}
