package store

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/state"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func (t *threads) Changed(
	ctx context.Context,
	change state.ThreadChange,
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

func (t *threads) Touch(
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

func (t *threads) forgetLocked(
	change state.ThreadChange,
) {
	st := t.stateLocked(change.ThreadID)
	st.Version++
	delete(t.states, change.ThreadID)
	t.rememberDeletedLocked(change.ThreadID)
	t.announcer.Announce(state.Announcement{
		Deleted: true,
		Thread: state.Thread{
			Record:  thread.Record{ID: change.ThreadID, SpaceID: change.Record.SpaceID},
			Version: st.Version,
		},
	})
}

func (t *threads) emitLocked(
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
	t.announcer.Announce(state.Announcement{Thread: t.buildLocked(threadID, st)})
}
