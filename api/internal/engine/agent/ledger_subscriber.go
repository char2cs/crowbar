package agent

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/unviewed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed/access"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store"
	eventport "github.com/char2cs/crowbar/api/internal/engine/agent/port/event"
)

type ledgerSubscriber struct {
	threads  store.Changes
	feed     access.Publishing
	unviewed unviewed.Unviewing
	moves    due.Watch
	running  presence.Running
	emitter  eventport.Emitter
	db       *sql.DB
}

func newLedgerSubscriber(
	stage *graph.Built,
	emitter eventport.Emitter,
	db *sql.DB,
) ledgerSubscriber {
	return ledgerSubscriber{
		threads:  stage.Snapshot.Changes,
		feed:     stage.Feeds.Publishing,
		unviewed: stage.Unviewed,
		moves:    stage.Moves.Watch,
		running:  stage.Live.Running,
		emitter:  emitter,
		db:       db,
	}
}

func (s ledgerSubscriber) Changed(
	threadID string,
	rows []ledger.Row,
	stateValue ledger.State,
) {
	ctx := context.Background()
	flip := s.threads.ApplyLedger(ctx, threadID, snapshot.LedgerChange{
		Facts: snapshot.FactsOf(stateValue),
		Moved: movedTurn(rows, stateValue),
	})
	s.track(threadID, stateValue)
	s.announceBusy(ctx, threadID, flip)
	s.feed.Appended(threadID, rows)
	s.unviewed.Changed(threadID, stateValue)
	if !movedRows(rows) {
		s.moves.Changed(threadID, stateValue)
	}
}

func (s ledgerSubscriber) announceBusy(
	ctx context.Context,
	threadID string,
	flip store.BusyFlip,
) {
	if !flip.Flipped {
		return
	}
	if err := s.emit(ctx, event.Fact{ID: uuid.NewString(), Name: event.ThreadChanged, Target: threadID, Space: flip.SpaceID}); err != nil {
		slog.WarnContext(ctx, "agent: announce a thread's working state", "thread_id", threadID, "err", err)
	}
}

func (s ledgerSubscriber) emit(
	ctx context.Context,
	fact event.Fact,
) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	if err = s.emitter.Emit(ctx, tx, fact); err != nil {
		return errors.Join(fmt.Errorf("emit: %w", err), tx.Rollback())
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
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

func movedRows(
	rows []ledger.Row,
) bool {
	for _, row := range rows {
		if row.Kind == ledger.KindMove {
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
