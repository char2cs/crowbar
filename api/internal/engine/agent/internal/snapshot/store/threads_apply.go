package store

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
)

func (t *liveThreads) Changed(
	ctx context.Context,
	change snapshot.ThreadChange,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, gone := t.deleted[change.ThreadID]; gone {
		return
	}
	if change.Forgotten {
		t.forgetLocked(change)
		return
	}
	st := t.stateLocked(change.ThreadID)
	if change.Version >= st.RecordVersion {
		record := change.Record
		record.ID = change.ThreadID
		st.Record, st.RecordVersion, st.Loaded = record, change.Version, true
	}
	t.emitLocked(ctx, change.ThreadID)
}

func (t *liveThreads) Touch(
	ctx context.Context,
	threadID string,
) {
	if threadID == "" {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.emitLocked(ctx, threadID)
}

func (t *liveThreads) forgetLocked(
	change snapshot.ThreadChange,
) {
	st := t.stateLocked(change.ThreadID)
	st.Version++
	delete(t.states, change.ThreadID)
	t.rememberDeletedLocked(change.ThreadID)
	t.announce(snapshot.Announcement{
		Deleted: true,
		Thread: snapshot.Thread{
			Record:  modelrecord.Record{ID: change.ThreadID, SpaceID: change.Record.SpaceID},
			Version: st.Version,
		},
	})
}

func (t *liveThreads) emitLocked(
	ctx context.Context,
	threadID string,
) {
	if _, gone := t.deleted[threadID]; gone {
		return
	}
	st := t.stateLocked(threadID)
	if err := t.loadLocked(ctx, threadID, st); err != nil {
		t.dropUnloadedLocked(threadID, st)
		return
	}
	st.Version++
	t.announce(snapshot.Announcement{Thread: t.buildLocked(threadID, st)})
}

func (t *liveThreads) ApplyLedger(
	ctx context.Context,
	threadID string,
	change snapshot.LedgerChange,
) (
	flip Flip,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, gone := t.deleted[threadID]; gone {
		return Flip{}
	}
	st := t.stateLocked(threadID)
	changed := st.Facts.DiffersFrom(change.Facts)
	flipped := st.Facts.Busy != change.Facts.Busy || st.Facts.Asking != change.Facts.Asking
	st.Facts, st.HasFacts = change.Facts, true
	if change.Moved || changed {
		t.emitLocked(ctx, threadID)
	}
	return Flip{Flipped: flipped && st.Loaded, SpaceID: st.Record.SpaceID}
}

func (t *liveThreads) preloadLedger(
	ctx context.Context,
	threadID string,
) error {
	if !t.needsFacts(threadID) {
		return nil
	}
	err := t.views.View(ctx, threadID, func(st ledger.State) error {
		t.installFacts(threadID, snapshot.FactsOf(st))
		return nil
	})
	if errors.Is(err, ledger.ErrUnreadableRow) {
		slog.ErrorContext(ctx, "snapshot: ledger unreadable", "thread_id", threadID, "err", err)
		t.installFacts(threadID, snapshot.LedgerFacts{})
		return nil
	}
	if err != nil {
		return fmt.Errorf("snapshot: ledger of %s: %w", threadID, err)
	}
	return nil
}

func (t *liveThreads) needsFacts(
	threadID string,
) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	_, gone := t.deleted[threadID]
	st := t.states[threadID]
	return !gone && (st == nil || !st.HasFacts)
}

func (t *liveThreads) installFacts(
	threadID string,
	facts snapshot.LedgerFacts,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, gone := t.deleted[threadID]; gone {
		return
	}
	if st := t.stateLocked(threadID); !st.HasFacts {
		st.Facts, st.HasFacts = facts, true
	}
}
