package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type ledgerSubscriber struct {
	threads  *snapshot.Threads
	feed     *snapshot.Feed
	unviewed *lifecycle.UnviewedEnd
	running  *thread.LiveRunning
}

func newLedgerSubscriber(
	stage *stages,
) ledgerSubscriber {
	return ledgerSubscriber{
		threads:  stage.snapshot,
		feed:     stage.feeds.feed,
		unviewed: stage.unviewed,
		running:  stage.live.running,
	}
}

func (s ledgerSubscriber) Changed(
	threadID string,
	rows []ledger.Row,
	state ledger.State,
) {
	ctx := context.Background()
	s.threads.ApplyLedger(ctx, threadID, snapshot.LedgerChange{
		Facts: snapshot.FactsOf(state),
		Moved: movedTurn(rows, state),
	})
	s.track(threadID, state)
	s.feed.Appended(threadID, rows)
	s.unviewed.Changed(threadID, state)
}

func (s ledgerSubscriber) track(
	threadID string,
	state ledger.State,
) {
	if state.Busy() {
		s.running.Begin(threadID)
		return
	}
	s.running.End(threadID)
}

func movedTurn(
	rows []ledger.Row,
	state ledger.State,
) bool {
	for _, row := range rows {
		if state.MovedTurn(row) && turnEdge(row.Kind) {
			return true
		}
	}
	return false
}

func turnEdge(
	kind ledger.Kind,
) bool {
	return kind == ledger.KindTurnStarted || kind == ledger.KindTurnEnded || kind == ledger.KindTurnFailed
}
