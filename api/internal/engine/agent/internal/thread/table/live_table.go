package table

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
)

type Table[X any] struct {
	mu        sync.Mutex
	byThread  map[string]*liveEntry[X]
	byRunner  map[string]*liveEntry[X]
	launching sync.Map
}

func NewTable[X any]() *Table[X] {
	return &Table[X]{byThread: map[string]*liveEntry[X]{}, byRunner: map[string]*liveEntry[X]{}}
}

func (t *Table[X]) Add(
	runner session.Runner,
) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, taken := t.byThread[runner.CurrentChatID]; taken {
		return fault.ErrHasLiveRunner
	}
	entry := &liveEntry[X]{runner: runner, turnOrder: &sync.Mutex{}, exited: make(chan struct{})}
	t.byThread[runner.CurrentChatID], t.byRunner[runner.ID] = entry, entry
	return nil
}

func (t *Table[X]) View(
	threadID string,
) (
	view View,
	ok bool,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	entry, ok := t.byThread[threadID]
	if !ok {
		return View{}, false
	}
	return View{
		Runner:  entry.runner,
		Started: entry.started,
		Exiting: entry.exiting,
		Claimed: entry.claimed,
		Exited:  entry.exited,
	}, true
}

func (t *Table[X]) ByThread(
	threadID string,
) (
	runner session.Runner,
	ok bool,
) {
	view, ok := t.View(threadID)
	return view.Runner, ok
}

func (t *Table[X]) ByRunner(
	runnerID string,
) (
	runner session.Runner,
	ok bool,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	entry, ok := t.byRunner[runnerID]
	if !ok {
		return session.Runner{}, false
	}
	return entry.runner, true
}

func (t *Table[X]) Settled(
	threadID string,
) (
	runner session.Runner,
	ok bool,
) {
	view, ok := t.View(threadID)
	settled := ok && view.Started && !view.Claimed
	if !settled {
		return session.Runner{}, false
	}
	return view.Runner, true
}

func (t *Table[X]) Started() (
	started []session.Runner,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	started = make([]session.Runner, 0, len(t.byRunner))
	for _, entry := range t.byRunner {
		if entry.started {
			started = append(started, entry.runner)
		}
	}
	return started
}

func (t *Table[X]) InTurnOrder(
	threadID string,
	run func(),
) {
	t.mu.Lock()
	entry, ok := t.byThread[threadID]
	t.mu.Unlock()
	if ok {
		entry.turnOrder.Lock()
		defer entry.turnOrder.Unlock()
	}
	run()
}

func (t *Table[X]) Unending(
	runnerID string,
) (
	runner session.Runner,
	ok bool,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	entry, ok := t.byRunner[runnerID]
	if !ok || entry.exiting {
		return session.Runner{}, false
	}
	return entry.runner, true
}

func (t *Table[X]) Update(
	runnerID string,
	change func(*session.Runner),
) (
	runner session.Runner,
	ok bool,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	entry, ok := t.byRunner[runnerID]
	if !ok || entry.claimed {
		return session.Runner{}, false
	}
	change(&entry.runner)
	return entry.runner, true
}

func (t *Table[X]) MarkStarted(
	runnerID string,
) (
	exitedEarly bool,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	entry, ok := t.byRunner[runnerID]
	if !ok {
		return false
	}
	entry.started = true
	return entry.exitedEarly
}

func (t *Table[X]) ExitBeforeStart(
	runnerID string,
) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	entry, ok := t.byRunner[runnerID]
	if !ok || entry.started {
		return false
	}
	entry.exitedEarly = true
	return true
}

func (t *Table[X]) MarkExiting(
	runnerID string,
	cause string,
) (
	exited <-chan struct{},
	ok bool,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	entry, ok := t.byRunner[runnerID]
	if !ok {
		return nil, false
	}
	t.noteCause(entry, cause)
	entry.exiting = true
	return entry.exited, true
}

func (t *Table[X]) NoteCause(
	runnerID string,
	cause string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if entry, ok := t.byRunner[runnerID]; ok {
		t.noteCause(entry, cause)
	}
}

func (t *Table[X]) KeepLive(
	runnerID string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if entry, ok := t.byRunner[runnerID]; ok && !entry.claimed {
		entry.exiting, entry.cause = false, ""
	}
}

func (t *Table[X]) NoteExit(
	runnerID string,
	exit X,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if entry, ok := t.byRunner[runnerID]; ok {
		entry.exit = exit
	}
}

func (t *Table[X]) ClaimExit(
	runnerID string,
) (
	claim Claim[X],
	ok bool,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	entry, ok := t.byRunner[runnerID]
	if !ok || entry.claimed {
		return Claim[X]{}, false
	}
	entry.claimed, entry.exiting = true, true
	return Claim[X]{Runner: entry.runner, Started: entry.started, Cause: entry.cause, Exit: entry.exit}, true
}

func (t *Table[X]) Remove(
	runnerID string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	entry, ok := t.byRunner[runnerID]
	if !ok {
		return
	}
	delete(t.byRunner, runnerID)
	delete(t.byThread, entry.runner.CurrentChatID)
	close(entry.exited)
}

func (t *Table[X]) ExitAll(
	cause string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, entry := range t.byRunner {
		t.noteCause(entry, cause)
		entry.exiting = true
	}
}

func (t *Table[X]) AwaitDormant(
	ctx context.Context,
	threadID string,
) (
	runner session.Runner,
	live bool,
	err error,
) {
	for {
		view, ok := t.View(threadID)
		if !ok {
			return session.Runner{}, false, nil
		}
		if !view.Exiting {
			return view.Runner, true, nil
		}
		select {
		case <-view.Exited:
		case <-ctx.Done():
			return session.Runner{}, false, ctx.Err()
		}
	}
}

func (t *Table[X]) BeginLaunch(
	runnerID string,
) (
	end func(),
) {
	t.launching.Store(runnerID, struct{}{})
	return func() {
		t.launching.Delete(runnerID)
	}
}

func (t *Table[X]) Launching(
	runnerID string,
) bool {
	_, launching := t.launching.Load(runnerID)
	return launching
}

func (t *Table[X]) ReplacementPhase(
	threadID string,
) phase.Phase {
	if _, live := t.ByThread(threadID); !live {
		return phase.PhaseStarting
	}
	return phase.PhaseSwitching
}

func (t *Table[X]) noteCause(
	entry *liveEntry[X],
	cause string,
) {
	if entry.cause == "" {
		entry.cause = cause
	}
}
