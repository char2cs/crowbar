package store

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/state"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func (t *Threads) ApplyLedger(
	ctx context.Context,
	threadID string,
	change state.LedgerChange,
) (
	flipped BusyFlip,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, gone := t.Deleted[threadID]; gone {
		return BusyFlip{}
	}
	st := t.stateLocked(threadID)
	changed := st.Facts.DiffersFrom(change.Facts)
	busyFlipped := st.Facts.Busy != change.Facts.Busy
	st.Facts, st.HasFacts = change.Facts, true
	if change.Moved || changed {
		t.emitLocked(ctx, threadID)
	}
	return BusyFlip{Flipped: busyFlipped && st.Loaded, SpaceID: st.Record.SpaceID}
}

func (t *Threads) preloadLedger(
	ctx context.Context,
	threadID string,
) error {
	if !t.needsFacts(threadID) {
		return nil
	}
	err := t.views.View(ctx, threadID, func(st transcript.AliasLedgerState) error {
		t.installFacts(threadID, state.FactsOf(st))
		return nil
	})
	if errors.Is(err, transcript.ErrLedgerUnreadableRow) {
		slog.ErrorContext(ctx, "snapshot: ledger unreadable", "thread_id", threadID, "err", err)
		t.installFacts(threadID, state.LedgerFacts{})
		return nil
	}
	if err != nil {
		return fmt.Errorf("snapshot: ledger of %s: %w", threadID, err)
	}
	return nil
}

func (t *Threads) needsFacts(
	threadID string,
) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	_, gone := t.Deleted[threadID]
	st := t.states[threadID]
	return !gone && (st == nil || !st.HasFacts)
}

func (t *Threads) installFacts(
	threadID string,
	facts state.LedgerFacts,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, gone := t.Deleted[threadID]; gone {
		return
	}
	if st := t.stateLocked(threadID); !st.HasFacts {
		st.Facts, st.HasFacts = facts, true
	}
}
