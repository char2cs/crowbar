package store

import (
	"context"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/runstate"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/state"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/notfound"
)

const deletedCap = 1024

type Threads interface {
	Get(
		ctx context.Context,
		threadID string,
	) (
		state.Thread,
		error,
	)
	GetMany(
		ctx context.Context,
		threadIDs []string,
	) (
		threads []state.Thread,
		err error,
	)
	Changed(
		ctx context.Context,
		change state.ThreadChange,
	)
	Touch(
		ctx context.Context,
		threadID string,
	)
	ApplyLedger(
		ctx context.Context,
		threadID string,
		change state.LedgerChange,
	) (
		flipped BusyFlip,
	)
}

type threads struct {
	mu           sync.Mutex
	base         int64
	states       map[string]*state.ThreadState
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
) Threads {
	return &threads{
		base:      base,
		states:    map[string]*state.ThreadState{},
		deleted:   map[string]struct{}{},
		records:   records,
		views:     views,
		runtime:   runtime,
		announcer: announcer,
	}
}

func (t *threads) Get(
	ctx context.Context,
	threadID string,
) (
	state.Thread,
	error,
) {
	if err := t.preloadLedger(ctx, threadID); err != nil {
		return state.Thread{}, err
	}
	if err := t.preloadRecord(ctx, threadID); err != nil {
		return state.Thread{}, err
	}
	return t.collect(ctx, threadID)
}

func (t *threads) GetMany(
	ctx context.Context,
	threadIDs []string,
) (
	threads []state.Thread,
	err error,
) {
	threads = make([]state.Thread, 0, len(threadIDs))
	for _, id := range threadIDs {
		view, getErr := t.Get(ctx, id)
		if notfound.Is(getErr) {
			continue
		}
		if getErr != nil {
			return nil, getErr
		}
		threads = append(threads, view)
	}
	return threads, nil
}

func (t *threads) collect(
	ctx context.Context,
	threadID string,
) (
	state.Thread,
	error,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, gone := t.deleted[threadID]; gone {
		return state.Thread{}, frame.ErrThreadDeleted
	}
	st := t.stateLocked(threadID)
	if err := t.loadLocked(ctx, threadID, st); err != nil {
		t.dropUnloadedLocked(threadID, st)
		return state.Thread{}, err
	}
	return t.buildLocked(threadID, st), nil
}

func (t *threads) stateLocked(
	threadID string,
) *state.ThreadState {
	st := t.states[threadID]
	if st == nil {
		st = &state.ThreadState{Version: t.base}
		t.states[threadID] = st
	}
	return st
}

func (t *threads) dropUnloadedLocked(
	threadID string,
	st *state.ThreadState,
) {
	if !st.Loaded {
		delete(t.states, threadID)
	}
}

func (t *threads) loadLocked(
	ctx context.Context,
	threadID string,
	st *state.ThreadState,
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
	if notfound.Is(err) {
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
	record thread.Record,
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
	st *state.ThreadState,
) (
	view state.Thread,
) {
	view = state.Thread{Record: st.Record, Version: st.Version, Ledger: st.Facts}
	view.Phase = t.runtime.Phases.Of(threadID)
	view.TerminalWait = t.runtime.Waits.TerminalWait(threadID)
	if live, ok := t.runtime.Runners.ByThread(threadID); ok {
		view.Live = &live
		view.AttachedSessionID, _ = t.runtime.Terminals.TerminalSession(live.ID)
	}
	if view.Phase == "" {
		view.Phase = thread.PhaseDormant
		if view.Live != nil {
			view.Phase = thread.PhaseLive
		}
	}
	return view
}
