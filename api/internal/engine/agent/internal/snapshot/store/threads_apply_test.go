package store_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store"
)

func TestThreadsChangedPublishesTheRecordWithAGrowingVersion(t *testing.T) {
	o := newOwner(record.Record{ID: "t1"})
	first, err := o.threads.Get(t.Context(), "t1")
	require.NoError(t, err)

	o.changes.Changed(t.Context(), snapshot.ThreadChange{
		ThreadID: "t1", Record: record.Record{Title: "renamed", SpaceID: "s1"}, Version: 2,
	})
	o.changes.Changed(t.Context(), snapshot.ThreadChange{
		ThreadID: "t1", Record: record.Record{Title: "again"}, Version: 3,
	})

	published := o.rec.last(t)
	assert.False(t, published.Deleted)
	assert.Equal(t, "t1", published.Thread.Record.ID)
	assert.Equal(t, "again", published.Thread.Record.Title)
	assert.Equal(t, first.Version+2, published.Thread.Version)
	got, err := o.threads.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, published.Thread.Version, got.Version)
}

func TestThreadsChangedStaleVersionStillAnnouncesButKeepsTheNewerRecord(t *testing.T) {
	o := newOwner()
	o.changes.Changed(t.Context(), snapshot.ThreadChange{
		ThreadID: "t1", Record: record.Record{Title: "new"}, Version: 5,
	})

	o.changes.Changed(t.Context(), snapshot.ThreadChange{
		ThreadID: "t1", Record: record.Record{Title: "old"}, Version: 4,
	})

	assert.Equal(t, 2, o.rec.count())
	assert.Equal(t, "new", o.rec.last(t).Thread.Record.Title)
}

func TestThreadsChangedForgottenAnnouncesDeletionOnceAndIgnoresLaterChanges(t *testing.T) {
	o := newOwner(record.Record{ID: "t1", SpaceID: "s1"})
	o.changes.Changed(t.Context(), snapshot.ThreadChange{ThreadID: "t1", Record: record.Record{SpaceID: "s1"}, Version: 1})

	o.changes.Changed(t.Context(), snapshot.ThreadChange{
		ThreadID: "t1", Record: record.Record{SpaceID: "s1"}, Forgotten: true,
	})
	announced := o.rec.count()
	deleted := o.rec.last(t)
	o.changes.Changed(t.Context(), snapshot.ThreadChange{ThreadID: "t1", Record: record.Record{Title: "late"}, Version: 9})
	o.changes.Touch(t.Context(), "t1")

	assert.True(t, deleted.Deleted)
	assert.Equal(t, record.Record{ID: "t1", SpaceID: "s1"}, deleted.Thread.Record)
	assert.Equal(t, announced, o.rec.count())
}

func TestThreadsTouchAnnouncesTheCurrentView(t *testing.T) {
	o := newOwner(record.Record{ID: "t1"})
	o.runtime.phases["t1"] = model.PhaseStopping

	o.changes.Touch(t.Context(), "t1")

	require.Equal(t, 1, o.rec.count())
	assert.Equal(t, model.PhaseStopping, o.rec.last(t).Thread.Phase)
}

func TestThreadsTouchAnnouncesNothingForAnEmptyOrUnknownThread(t *testing.T) {
	for _, threadID := range []string{"", "nope"} {
		o := newOwner(record.Record{ID: "t1"})

		o.changes.Touch(t.Context(), threadID)

		assert.Zero(t, o.rec.count())
	}
}

func TestThreadsApplyLedgerBumpsTheVersionOnlyWhenFactsChange(t *testing.T) {
	o := newOwner(record.Record{ID: "t1", ProviderID: "p1"})
	before, err := o.threads.Get(t.Context(), "t1")
	require.NoError(t, err)
	facts := snapshot.FactsOf(BoundTo(t, [2]string{"p1", "S1"}))

	o.changes.ApplyLedger(t.Context(), "t1", snapshot.LedgerChange{Facts: facts})
	announced := o.rec.last(t)
	o.changes.ApplyLedger(t.Context(), "t1", snapshot.LedgerChange{Facts: snapshot.FactsOf(BoundTo(t, [2]string{"p1", "S1"}))})

	assert.Greater(t, announced.Thread.Version, before.Version)
	bound, ok := announced.Thread.Conversation()
	require.True(t, ok)
	assert.Equal(t, "S1", bound.SessionID)
	assert.Equal(t, 1, o.rec.count(), "the same facts announce nothing")
}

func TestThreadsApplyLedgerAnnouncesBusyFlipsAndMovedTurns(t *testing.T) {
	o := newOwner(record.Record{ID: "t1", SpaceID: "s1"})
	_, err := o.threads.Get(t.Context(), "t1")
	require.NoError(t, err)
	tests := []struct {
		name      string
		change    snapshot.LedgerChange
		wantCount int
	}{
		{"busy starts", snapshot.LedgerChange{Facts: snapshot.LedgerFacts{Busy: true}}, 1},
		{"busy unchanged", snapshot.LedgerChange{Facts: snapshot.LedgerFacts{Busy: true}}, 1},
		{"a moved turn announces the same facts", snapshot.LedgerChange{Facts: snapshot.LedgerFacts{Busy: true}, Moved: true}, 2},
		{"busy ends", snapshot.LedgerChange{Facts: snapshot.LedgerFacts{}, Moved: true}, 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			o.changes.ApplyLedger(t.Context(), "t1", tc.change)

			assert.Equal(t, tc.wantCount, o.rec.count())
		})
	}
}

func TestThreadsApplyLedgerFlipsWhenAThreadStartsOrStopsWorkingAskingOrMoving(t *testing.T) {
	o := newOwner(record.Record{ID: "t1", SpaceID: "s1"})
	_, err := o.threads.Get(t.Context(), "t1")
	require.NoError(t, err)
	tests := []struct {
		name  string
		facts snapshot.LedgerFacts
		want  bool
	}{
		{"it works", snapshot.LedgerFacts{Busy: true}, true},
		{"it still works", snapshot.LedgerFacts{Busy: true}, false},
		{"it asks", snapshot.LedgerFacts{Busy: true, Asking: true}, true},
		{"it still asks", snapshot.LedgerFacts{Busy: true, Asking: true}, false},
		{"it is answered", snapshot.LedgerFacts{Busy: true}, true},
		{"it is to move", snapshot.LedgerFacts{Busy: true, PendingMove: &runner.Move{RequestID: "m1"}}, true},
		{"it is still to move", snapshot.LedgerFacts{Busy: true, PendingMove: &runner.Move{RequestID: "m1"}}, false},
		{"another is dropped behind it", snapshot.LedgerFacts{Busy: true, PendingMove: &runner.Move{RequestID: "m1", Following: []string{"t2"}}}, true},
		{"a third is dropped behind both", snapshot.LedgerFacts{Busy: true, PendingMove: &runner.Move{RequestID: "m1", Following: []string{"t2", "t3"}}}, true},
		{"the same are still behind it", snapshot.LedgerFacts{Busy: true, PendingMove: &runner.Move{RequestID: "m1", Following: []string{"t2", "t3"}}}, false},
		{"it is to move elsewhere", snapshot.LedgerFacts{Busy: true, PendingMove: &runner.Move{RequestID: "m2"}}, true},
		{"its move is called off", snapshot.LedgerFacts{Busy: true}, true},
		{"it rests", snapshot.LedgerFacts{}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			flip := o.changes.ApplyLedger(t.Context(), "t1", snapshot.LedgerChange{Facts: tc.facts})

			assert.Equal(t, store.Flip{Flipped: tc.want, SpaceID: "s1"}, flip)
		})
	}
}

func TestThreadsApplyLedgerAnnouncesTheDifferenceFactsOfAThreadMakesVisible(t *testing.T) {
	o := newOwner(record.Record{ID: "t1"})
	st := ledger.State{ChatID: "t1"}

	Appended(t, &st, ledger.KindRunnerStarted, runner.Started{RunnerID: "r1", Provider: "claude"})
	o.changes.ApplyLedger(t.Context(), "t1", snapshot.LedgerChange{Facts: snapshot.FactsOf(st)})
	Appended(t, &st, ledger.KindRunnerExited, runner.Exited{RunnerID: "r1", Reason: "stopped"})
	o.changes.ApplyLedger(t.Context(), "t1", snapshot.LedgerChange{Facts: snapshot.FactsOf(st)})

	exit := o.rec.last(t).Thread.Ledger.LastExit
	require.NotNil(t, exit)
	assert.Equal(t, "r1", exit.RunnerID)
}

func TestThreadsApplyLedgerOnADeletedThreadIsIgnored(t *testing.T) {
	o := newOwner(record.Record{ID: "t1"})
	o.changes.Changed(t.Context(), snapshot.ThreadChange{ThreadID: "t1", Forgotten: true})
	announced := o.rec.count()

	o.changes.ApplyLedger(t.Context(), "t1", snapshot.LedgerChange{Facts: snapshot.LedgerFacts{Busy: true}, Moved: true})

	assert.Equal(t, announced, o.rec.count())
}

func TestThreadsGetNeverReplacesPublishedFactsWithAnOlderRead(t *testing.T) {
	o := newOwner(record.Record{ID: "t1", ProviderID: "p1"})
	stale := BoundTo(t, [2]string{"p1", "S1"})
	published := snapshot.FactsOf(BoundTo(t, [2]string{"p1", "S1"}, [2]string{"p1", "S2"}))
	o.views.states["t1"] = stale
	o.views.onRead = func() {
		o.changes.ApplyLedger(t.Context(), "t1", snapshot.LedgerChange{Facts: published})
	}

	got, err := o.threads.Get(t.Context(), "t1")

	require.NoError(t, err)
	bound, _ := got.Conversation()
	assert.Equal(t, "S2", bound.SessionID)
}

func Appended(
	t *testing.T,
	st *ledger.State,
	kind ledger.Kind,
	body any,
) {
	t.Helper()
	row, err := ledger.NewRow(kind, "", "", body)
	require.NoError(t, err)
	row.Seq, row.At = st.Head()+1, epochTime()
	st.Apply(row)
}

func epochTime() time.Time { return time.Unix(testEpoch, 0).UTC() }

func BoundTo(
	t *testing.T,
	sessions ...[2]string,
) (
	st ledger.State,
) {
	t.Helper()
	st = ledger.State{ChatID: "t1"}
	for i, ps := range sessions {
		row, err := session.Assign(st, ps[0], ps[1])
		require.NoError(t, err)
		row.Seq, row.At = int64(i+1), epochTime()
		st.Apply(row)
	}
	return st
}

const testEpoch = 1_000
