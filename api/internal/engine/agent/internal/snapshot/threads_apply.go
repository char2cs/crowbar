package snapshot

import (
	"context"

	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

func (t *Threads) Changed(
	ctx context.Context,
	change ThreadChange,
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
	if change.Version >= st.recordVersion {
		record := change.Record
		record.ID = change.ThreadID
		st.record, st.recordVersion, st.loaded = record, change.Version, true
	}
	t.emitLocked(ctx, change.ThreadID)
}

func (t *Threads) Touch(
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

func (t *Threads) forgetLocked(
	change ThreadChange,
) {
	st := t.stateLocked(change.ThreadID)
	st.version++
	delete(t.states, change.ThreadID)
	t.rememberDeletedLocked(change.ThreadID)
	t.announcer.Announce(Announcement{
		Deleted: true,
		Thread: Thread{
			Record:  threadrecord.Record{ID: change.ThreadID, SpaceID: change.Record.SpaceID},
			Version: st.version,
		},
	})
}

func (t *Threads) emitLocked(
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
	st.version++
	t.announcer.Announce(Announcement{Thread: t.buildLocked(threadID, st)})
}
