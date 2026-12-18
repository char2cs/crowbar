package agent

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
	threadrunning "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/running"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type ledgerSubscriber struct {
	threads  *snapshot.Threads
	feed     *snapshot.Feed
	unviewed *lifecycle.UnviewedEnd
	moves    *lifecycle.DueWatch
	running  *threadrunning.Running
	emitter  port.Emitter
	db       *sql.DB
}

func newLedgerSubscriber(
	stage *stages,
	emitter port.Emitter,
	db *sql.DB,
) ledgerSubscriber {
	return ledgerSubscriber{
		threads:  stage.snapshot,
		feed:     stage.feeds.feed,
		unviewed: stage.unviewed,
		moves:    stage.moves.watch,
		running:  stage.live.running,
		emitter:  emitter,
		db:       db,
	}
}

func (s ledgerSubscriber) Changed(
	threadID string,
	rows []ledger.Row,
	state ledger.State,
) {
	ctx := context.Background()
	flip := s.threads.ApplyLedger(ctx, threadID, snapshot.LedgerChange{
		Facts: snapshot.FactsOf(state),
		Moved: movedTurn(rows, state),
	})
	s.track(threadID, state)
	s.announceBusy(ctx, threadID, flip)
	s.feed.Appended(threadID, rows)
	s.unviewed.Changed(threadID, state)
	if !movedRows(rows) {
		s.moves.Changed(threadID, state)
	}
}

func (s ledgerSubscriber) announceBusy(
	ctx context.Context,
	threadID string,
	flip snapshot.BusyFlip,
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
