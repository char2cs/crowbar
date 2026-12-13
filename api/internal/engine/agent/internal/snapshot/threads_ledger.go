package snapshot

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func (t *Threads) ApplyLedger(
	ctx context.Context,
	threadID string,
	change LedgerChange,
) (
	flipped BusyFlip,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, gone := t.deleted[threadID]; gone {
		return BusyFlip{}
	}
	st := t.stateLocked(threadID)
	changed := st.facts.differsFrom(change.Facts)
	busyFlipped := st.facts.Busy != change.Facts.Busy
	st.facts, st.hasFacts = change.Facts, true
	if change.Moved || changed {
		t.emitLocked(ctx, threadID)
	}
	return BusyFlip{Flipped: busyFlipped && st.loaded, SpaceID: st.record.SpaceID}
}

func (t *Threads) preloadLedger(
	ctx context.Context,
	threadID string,
) error {
	if !t.needsFacts(threadID) {
		return nil
	}
	err := t.views.View(ctx, threadID, func(st transcript.AliasLedgerState) error {
		t.installFacts(threadID, FactsOf(st))
		return nil
	})
	if errors.Is(err, transcript.ErrLedgerUnreadableRow) {
		slog.ErrorContext(ctx, "snapshot: ledger unreadable", "thread_id", threadID, "err", err)
		t.installFacts(threadID, LedgerFacts{})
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
	_, gone := t.deleted[threadID]
	st := t.states[threadID]
	return !gone && (st == nil || !st.hasFacts)
}

func (t *Threads) installFacts(
	threadID string,
	facts LedgerFacts,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, gone := t.deleted[threadID]; gone {
		return
	}
	if st := t.stateLocked(threadID); !st.hasFacts {
		st.facts, st.hasFacts = facts, true
	}
}
