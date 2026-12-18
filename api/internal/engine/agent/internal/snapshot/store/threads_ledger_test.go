package store_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/internal/fixture/threadfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/state"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestThreadsApplyLedgerBumpsTheVersionOnlyWhenFactsChange(t *testing.T) {
	o := newOwner(thread.Record{ID: "t1", ProviderID: "p1"})
	before, err := o.threads.Get(t.Context(), "t1")
	require.NoError(t, err)
	facts := state.FactsOf(threadfix.BoundTo(t, [2]string{"p1", "S1"}))

	o.threads.ApplyLedger(t.Context(), "t1", state.LedgerChange{Facts: facts})
	announced := o.rec.last(t)
	o.threads.ApplyLedger(t.Context(), "t1", state.LedgerChange{Facts: state.FactsOf(threadfix.BoundTo(t, [2]string{"p1", "S1"}))})

	assert.Greater(t, announced.Thread.Version, before.Version)
	session, ok := announced.Thread.Conversation()
	require.True(t, ok)
	assert.Equal(t, "S1", session.SessionID)
	assert.Equal(t, 1, o.rec.count(), "the same facts announce nothing")
}

func TestThreadsApplyLedgerAnnouncesBusyFlipsAndMovedTurns(t *testing.T) {
	o := newOwner(thread.Record{ID: "t1", SpaceID: "s1"})
	_, err := o.threads.Get(t.Context(), "t1")
	require.NoError(t, err)
	tests := []struct {
		name      string
		change    state.LedgerChange
		wantCount int
	}{
		{"busy starts", state.LedgerChange{Facts: state.LedgerFacts{Busy: true}}, 1},
		{"busy unchanged", state.LedgerChange{Facts: state.LedgerFacts{Busy: true}}, 1},
		{"a moved turn announces the same facts", state.LedgerChange{Facts: state.LedgerFacts{Busy: true}, Moved: true}, 2},
		{"busy ends", state.LedgerChange{Facts: state.LedgerFacts{}, Moved: true}, 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			o.threads.ApplyLedger(t.Context(), "t1", tc.change)

			assert.Equal(t, tc.wantCount, o.rec.count())
		})
	}
}

func TestThreadsApplyLedgerAnnouncesTheDifferenceFactsOfAThreadMakesVisible(t *testing.T) {
	o := newOwner(thread.Record{ID: "t1"})
	st := transcript.AliasLedgerState{ChatID: "t1"}

	threadfix.Appended(t, &st, ledger.KindRunnerStarted, ledger.RunnerStarted{RunnerID: "r1", Provider: "claude"})
	o.threads.ApplyLedger(t.Context(), "t1", state.LedgerChange{Facts: state.FactsOf(st)})
	threadfix.Appended(t, &st, ledger.KindRunnerExited, ledger.RunnerExited{RunnerID: "r1", Reason: "stopped"})
	o.threads.ApplyLedger(t.Context(), "t1", state.LedgerChange{Facts: state.FactsOf(st)})

	exit := o.rec.last(t).Thread.Ledger.LastExit
	require.NotNil(t, exit)
	assert.Equal(t, "r1", exit.RunnerID)
}

func TestThreadsApplyLedgerOnADeletedThreadIsIgnored(t *testing.T) {
	o := newOwner(thread.Record{ID: "t1"})
	o.threads.Changed(t.Context(), state.ThreadChange{ThreadID: "t1", Forgotten: true})
	announced := o.rec.count()

	o.threads.ApplyLedger(t.Context(), "t1", state.LedgerChange{Facts: state.LedgerFacts{Busy: true}, Moved: true})

	assert.Equal(t, announced, o.rec.count())
}

func TestThreadsGetNeverReplacesPublishedFactsWithAnOlderRead(t *testing.T) {
	o := newOwner(thread.Record{ID: "t1", ProviderID: "p1"})
	stale := threadfix.BoundTo(t, [2]string{"p1", "S1"})
	published := state.FactsOf(threadfix.BoundTo(t, [2]string{"p1", "S1"}, [2]string{"p1", "S2"}))
	o.views.states["t1"] = stale
	o.views.onRead = func() {
		o.threads.ApplyLedger(t.Context(), "t1", state.LedgerChange{Facts: published})
	}

	got, err := o.threads.Get(t.Context(), "t1")

	require.NoError(t, err)
	session, _ := got.Conversation()
	assert.Equal(t, "S2", session.SessionID)
}
