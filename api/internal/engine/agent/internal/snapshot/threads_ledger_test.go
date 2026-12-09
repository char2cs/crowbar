package snapshot_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestThreadsApplyLedgerBumpsTheVersionOnlyWhenFactsChange(t *testing.T) {
	o := newOwner(thread.Record{ID: "t1", ProviderID: "p1"})
	before, err := o.threads.Get(t.Context(), "t1")
	require.NoError(t, err)
	facts := snapshot.FactsOf(boundTo(t, [2]string{"p1", "S1"}))

	o.threads.ApplyLedger(t.Context(), "t1", snapshot.LedgerChange{Facts: facts})
	announced := o.rec.last(t)
	o.threads.ApplyLedger(t.Context(), "t1", snapshot.LedgerChange{Facts: snapshot.FactsOf(boundTo(t, [2]string{"p1", "S1"}))})

	assert.Greater(t, announced.Thread.Version, before.Version)
	session, ok := announced.Thread.Conversation()
	require.True(t, ok)
	assert.Equal(t, "S1", session.SessionID)
	assert.Equal(t, 1, o.rec.count(), "the same facts announce nothing")
}

func TestThreadsApplyLedgerReportsBusyFlipsAndTheSpace(t *testing.T) {
	o := newOwner(thread.Record{ID: "t1", SpaceID: "s1"})
	_, err := o.threads.Get(t.Context(), "t1")
	require.NoError(t, err)
	tests := []struct {
		name        string
		change      snapshot.LedgerChange
		wantFlipped bool
		wantCount   int
	}{
		{"busy starts", snapshot.LedgerChange{Facts: snapshot.LedgerFacts{Busy: true}}, true, 1},
		{"busy unchanged", snapshot.LedgerChange{Facts: snapshot.LedgerFacts{Busy: true}}, false, 1},
		{"a moved turn announces the same facts", snapshot.LedgerChange{Facts: snapshot.LedgerFacts{Busy: true}, Moved: true}, false, 2},
		{"busy ends", snapshot.LedgerChange{Facts: snapshot.LedgerFacts{}, Moved: true}, true, 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			flipped, spaceID := o.threads.ApplyLedger(t.Context(), "t1", tc.change)

			assert.Equal(t, tc.wantFlipped, flipped)
			assert.Equal(t, "s1", spaceID)
			assert.Equal(t, tc.wantCount, o.rec.count())
		})
	}
}

func TestThreadsApplyLedgerAnnouncesTheDifferenceFactsOfAThreadMakesVisible(t *testing.T) {
	o := newOwner(thread.Record{ID: "t1"})
	st := transcript.AliasLedgerState{ChatID: "t1"}

	appended(t, &st, ledger.KindRunnerStarted, ledger.RunnerStarted{RunnerID: "r1", Provider: "claude"})
	o.threads.ApplyLedger(t.Context(), "t1", snapshot.LedgerChange{Facts: snapshot.FactsOf(st)})
	appended(t, &st, ledger.KindRunnerExited, ledger.RunnerExited{RunnerID: "r1", Reason: "stopped"})
	o.threads.ApplyLedger(t.Context(), "t1", snapshot.LedgerChange{Facts: snapshot.FactsOf(st)})

	exit := o.rec.last(t).Thread.Ledger.LastExit
	require.NotNil(t, exit)
	assert.Equal(t, "r1", exit.RunnerID)
}

func TestThreadsApplyLedgerOnADeletedThreadIsIgnored(t *testing.T) {
	o := newOwner(thread.Record{ID: "t1"})
	o.threads.Changed(t.Context(), snapshot.ThreadChange{ThreadID: "t1", Forgotten: true})
	announced := o.rec.count()

	flipped, spaceID := o.threads.ApplyLedger(t.Context(), "t1", snapshot.LedgerChange{Facts: snapshot.LedgerFacts{Busy: true}, Moved: true})

	assert.False(t, flipped)
	assert.Empty(t, spaceID)
	assert.Equal(t, announced, o.rec.count())
}

func TestThreadsGetNeverReplacesPublishedFactsWithAnOlderRead(t *testing.T) {
	o := newOwner(thread.Record{ID: "t1", ProviderID: "p1"})
	stale := boundTo(t, [2]string{"p1", "S1"})
	published := snapshot.FactsOf(boundTo(t, [2]string{"p1", "S1"}, [2]string{"p1", "S2"}))
	o.views.states["t1"] = stale
	o.views.onRead = func() {
		o.threads.ApplyLedger(t.Context(), "t1", snapshot.LedgerChange{Facts: published})
	}

	got, err := o.threads.Get(t.Context(), "t1")

	require.NoError(t, err)
	session, _ := got.Conversation()
	assert.Equal(t, "S2", session.SessionID)
}
