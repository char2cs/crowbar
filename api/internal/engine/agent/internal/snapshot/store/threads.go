package store

import (
	"context"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store/runstate"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/admission"
)

const deletedCap = 1024

type Threads interface {
	Get(
		ctx context.Context,
		threadID string,
	) (
		snapshot.Thread,
		error,
	)
}

type threads struct {
	mu           sync.Mutex
	base         int64
	states       map[string]*snapshot.ThreadState
	deleted      map[string]struct{}
	deletedOrder []string
	records      Records
	views        runstate.Views
	runtime      runstate.Runtime
	announcer    Announcer
}

func NewThreads(
	base int64,
	records Records,
	views runstate.Views,
	runtime runstate.Runtime,
	announcer Announcer,
) (
	Threads,
	Changes,
) {
	impl := &threads{
		base:      base,
		states:    map[string]*snapshot.ThreadState{},
		deleted:   map[string]struct{}{},
		records:   records,
		views:     views,
		runtime:   runtime,
		announcer: announcer,
	}
	return impl, impl
}

func (t *threads) Get(
	ctx context.Context,
	threadID string,
) (
	snapshot.Thread,
	error,
) {
	if err := t.preloadLedger(ctx, threadID); err != nil {
		return snapshot.Thread{}, err
	}
	if err := t.preloadRecord(ctx, threadID); err != nil {
		return snapshot.Thread{}, err
	}
	return t.collect(ctx, threadID)
}

func (t *threads) collect(
	ctx context.Context,
	threadID string,
) (
	snapshot.Thread,
	error,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, gone := t.deleted[threadID]; gone {
		return snapshot.Thread{}, frame.ErrThreadDeleted
	}
	st := t.stateLocked(threadID)
	if err := t.loadLocked(ctx, threadID, st); err != nil {
		t.dropUnloadedLocked(threadID, st)
		return snapshot.Thread{}, err
	}
	return t.buildLocked(threadID, st), nil
}

func (t *threads) stateLocked(
	threadID string,
) *snapshot.ThreadState {
	st := t.states[threadID]
	if st == nil {
		st = &snapshot.ThreadState{Version: t.base}
		t.states[threadID] = st
	}
	return st
}

func (t *threads) dropUnloadedLocked(
	threadID string,
	st *snapshot.ThreadState,
) {
	if !st.Loaded {
		delete(t.states, threadID)
	}
}

func (t *threads) loadLocked(
	ctx context.Context,
	threadID string,
	st *snapshot.ThreadState,
) error {
	if st.Loaded {
		return nil
	}
	record, err := t.records.Get(ctx, threadID)
	if err != nil {
		return fmt.Errorf("snapshot: load %s: %w", threadID, err)
	}
	st.Record, st.Loaded = record, true
	return nil
}

func (t *threads) rememberDeletedLocked(
	threadID string,
) {
	t.deleted[threadID] = struct{}{}
	t.deletedOrder = append(t.deletedOrder, threadID)
	if len(t.deletedOrder) > deletedCap {
		delete(t.deleted, t.deletedOrder[0])
		t.deletedOrder = t.deletedOrder[1:]
	}
}

func (t *threads) preloadRecord(
	ctx context.Context,
	threadID string,
) error {
	if !t.needsRecord(threadID) {
		return nil
	}
	record, err := t.records.Get(ctx, threadID)
	if admission.NotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("snapshot: preload %s: %w", threadID, err)
	}
	t.installRecord(threadID, record)
	return nil
}

func (t *threads) needsRecord(
	threadID string,
) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	_, gone := t.deleted[threadID]
	st := t.states[threadID]
	return !gone && (st == nil || !st.Loaded)
}

func (t *threads) installRecord(
	threadID string,
	record modelrecord.Record,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, gone := t.deleted[threadID]; gone {
		return
	}
	if st := t.stateLocked(threadID); !st.Loaded {
		st.Record, st.Loaded = record, true
	}
}

func (t *threads) buildLocked(
	threadID string,
	st *snapshot.ThreadState,
) (
	view snapshot.Thread,
) {
	view = snapshot.Thread{Record: st.Record, Version: st.Version, Ledger: st.Facts}
	view.Phase = t.runtime.Phases.Of(threadID)
	view.TerminalWait = t.runtime.Waits.TerminalWait(threadID)
	if live, ok := t.runtime.Runners.ByThread(threadID); ok {
		view.Live = &live
		view.AttachedSessionID, _ = t.runtime.Terminals.TerminalSession(live.ID)
	}
	if view.Phase == "" {
		view.Phase = model.PhaseDormant
		if view.Live != nil {
			view.Phase = model.PhaseLive
		}
	}
	return view
}
