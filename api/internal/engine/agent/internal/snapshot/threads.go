package snapshot

import (
	"context"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

const deletedCap = 1024

type Threads struct {
	mu           sync.Mutex
	base         int64
	states       map[string]*threadState
	deleted      map[string]struct{}
	deletedOrder []string
	records      Records
	views        Views
	runtime      Runtime
	announcer    Announcer
}

func NewThreads(
	base int64,
	records Records,
	views Views,
	runtime Runtime,
	announcer Announcer,
) *Threads {
	return &Threads{
		base:      base,
		states:    map[string]*threadState{},
		deleted:   map[string]struct{}{},
		records:   records,
		views:     views,
		runtime:   runtime,
		announcer: announcer,
	}
}

func (t *Threads) Get(
	ctx context.Context,
	threadID string,
) (
	Thread,
	error,
) {
	if err := t.preloadLedger(ctx, threadID); err != nil {
		return Thread{}, err
	}
	if err := t.preloadRecord(ctx, threadID); err != nil {
		return Thread{}, err
	}
	return t.collect(ctx, threadID)
}

func (t *Threads) GetMany(
	ctx context.Context,
	threadIDs []string,
) (
	threads []Thread,
	err error,
) {
	threads = make([]Thread, 0, len(threadIDs))
	for _, id := range threadIDs {
		view, getErr := t.Get(ctx, id)
		if transcript.IsNotFound(getErr) {
			continue
		}
		if getErr != nil {
			return nil, getErr
		}
		threads = append(threads, view)
	}
	return threads, nil
}

func (t *Threads) collect(
	ctx context.Context,
	threadID string,
) (
	Thread,
	error,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, gone := t.deleted[threadID]; gone {
		return Thread{}, ErrThreadDeleted
	}
	st := t.stateLocked(threadID)
	if err := t.loadLocked(ctx, threadID, st); err != nil {
		t.dropUnloadedLocked(threadID, st)
		return Thread{}, err
	}
	return t.buildLocked(threadID, st), nil
}

func (t *Threads) stateLocked(
	threadID string,
) *threadState {
	st := t.states[threadID]
	if st == nil {
		st = &threadState{version: t.base}
		t.states[threadID] = st
	}
	return st
}

func (t *Threads) dropUnloadedLocked(
	threadID string,
	st *threadState,
) {
	if !st.loaded {
		delete(t.states, threadID)
	}
}

func (t *Threads) loadLocked(
	ctx context.Context,
	threadID string,
	st *threadState,
) error {
	if st.loaded {
		return nil
	}
	record, err := t.records.Get(ctx, threadID)
	if err != nil {
		return fmt.Errorf("snapshot: load %s: %w", threadID, err)
	}
	st.record, st.loaded = record, true
	return nil
}

func (t *Threads) rememberDeletedLocked(
	threadID string,
) {
	t.deleted[threadID] = struct{}{}
	t.deletedOrder = append(t.deletedOrder, threadID)
	if len(t.deletedOrder) > deletedCap {
		delete(t.deleted, t.deletedOrder[0])
		t.deletedOrder = t.deletedOrder[1:]
	}
}

func (t *Threads) preloadRecord(
	ctx context.Context,
	threadID string,
) error {
	if !t.needsRecord(threadID) {
		return nil
	}
	record, err := t.records.Get(ctx, threadID)
	if transcript.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("snapshot: preload %s: %w", threadID, err)
	}
	t.installRecord(threadID, record)
	return nil
}

func (t *Threads) needsRecord(
	threadID string,
) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	_, gone := t.deleted[threadID]
	st := t.states[threadID]
	return !gone && (st == nil || !st.loaded)
}

func (t *Threads) installRecord(
	threadID string,
	record threadrecord.Record,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, gone := t.deleted[threadID]; gone {
		return
	}
	if st := t.stateLocked(threadID); !st.loaded {
		st.record, st.loaded = record, true
	}
}

func (t *Threads) buildLocked(
	threadID string,
	st *threadState,
) (
	view Thread,
) {
	view = Thread{Record: st.record, Version: st.version, Ledger: st.facts}
	view.Phase = t.runtime.Phases.Of(threadID)
	view.TerminalWait = t.runtime.Waits.TerminalWait(threadID)
	if live, ok := t.runtime.Runners.ByThread(threadID); ok {
		view.Live = &live
		view.AttachedSessionID, _ = t.runtime.Terminals.TerminalSession(live.ID)
	}
	if view.Phase == "" {
		view.Phase = phase.PhaseDormant
		if view.Live != nil {
			view.Phase = phase.PhaseLive
		}
	}
	return view
}
