package table

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Table[X any] struct {
	mu        sync.Mutex
	byThread  map[string]*entry[X]
	byRunner  map[string]*entry[X]
	launching sync.Map
}

func NewTable[X any]() *Table[X] {
	return &Table[X]{byThread: map[string]*entry[X]{}, byRunner: map[string]*entry[X]{}}
}

func (t *Table[X]) Add(
	runner model.Runner,
) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, taken := t.byThread[runner.CurrentChatID]; taken {
		return record.ErrHasLiveRunner
	}
	tracked := &entry[X]{runner: runner, turnOrder: &sync.Mutex{}, exited: make(chan struct{})}
	t.byThread[runner.CurrentChatID], t.byRunner[runner.ID] = tracked, tracked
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
	tracked, ok := t.byThread[threadID]
	if !ok {
		return View{}, false
	}
	return View{
		Runner:  tracked.runner,
		Started: tracked.started,
		Exiting: tracked.exiting,
		Claimed: tracked.claimed,
		Exited:  tracked.exited,
	}, true
}

func (t *Table[X]) ByThread(
	threadID string,
) (
	runner model.Runner,
	ok bool,
) {
	view, ok := t.View(threadID)
	return view.Runner, ok
}

func (t *Table[X]) ByRunner(
	runnerID string,
) (
	runner model.Runner,
	ok bool,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	tracked, ok := t.byRunner[runnerID]
	if !ok {
		return model.Runner{}, false
	}
	return tracked.runner, true
}

func (t *Table[X]) Settled(
	threadID string,
) (
	runner model.Runner,
	ok bool,
) {
	view, ok := t.View(threadID)
	settled := ok && view.Started && !view.Claimed
	if !settled {
		return model.Runner{}, false
	}
	return view.Runner, true
}

func (t *Table[X]) Started() (
	started []model.Runner,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	started = make([]model.Runner, 0, len(t.byRunner))
	for _, tracked := range t.byRunner {
		if tracked.started {
			started = append(started, tracked.runner)
		}
	}
	return started
}

func (t *Table[X]) InTurnOrder(
	threadID string,
	run func(),
) {
	t.mu.Lock()
	tracked, ok := t.byThread[threadID]
	t.mu.Unlock()
	if ok {
		tracked.turnOrder.Lock()
		defer tracked.turnOrder.Unlock()
	}
	run()
}

func (t *Table[X]) Unending(
	runnerID string,
) (
	runner model.Runner,
	ok bool,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	tracked, ok := t.byRunner[runnerID]
	if !ok || tracked.exiting {
		return model.Runner{}, false
	}
	return tracked.runner, true
}

func (t *Table[X]) Update(
	runnerID string,
	change func(*model.Runner),
) (
	runner model.Runner,
	ok bool,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	tracked, ok := t.byRunner[runnerID]
	if !ok || tracked.claimed {
		return model.Runner{}, false
	}
	change(&tracked.runner)
	return tracked.runner, true
}

func (t *Table[X]) MarkStarted(
	runnerID string,
) (
	exitedEarly bool,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	tracked, ok := t.byRunner[runnerID]
	if !ok {
		return false
	}
	tracked.started = true
	return tracked.exitedEarly
}

func (t *Table[X]) ExitBeforeStart(
	runnerID string,
) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	tracked, ok := t.byRunner[runnerID]
	if !ok || tracked.started {
		return false
	}
	tracked.exitedEarly = true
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
	tracked, ok := t.byRunner[runnerID]
	if !ok {
		return nil, false
	}
	t.noteCause(tracked, cause)
	tracked.exiting = true
	return tracked.exited, true
}

func (t *Table[X]) NoteCause(
	runnerID string,
	cause string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if tracked, ok := t.byRunner[runnerID]; ok {
		t.noteCause(tracked, cause)
	}
}

func (t *Table[X]) KeepLive(
	runnerID string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if tracked, ok := t.byRunner[runnerID]; ok && !tracked.claimed {
		tracked.exiting, tracked.cause = false, ""
	}
}

func (t *Table[X]) NoteExit(
	runnerID string,
	exit X,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if tracked, ok := t.byRunner[runnerID]; ok {
		tracked.exit = exit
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
	tracked, ok := t.byRunner[runnerID]
	if !ok || tracked.claimed {
		return Claim[X]{}, false
	}
	tracked.claimed, tracked.exiting = true, true
	return Claim[X]{Runner: tracked.runner, Started: tracked.started, Cause: tracked.cause, Exit: tracked.exit}, true
}

func (t *Table[X]) Remove(
	runnerID string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	tracked, ok := t.byRunner[runnerID]
	if !ok {
		return
	}
	delete(t.byRunner, runnerID)
	delete(t.byThread, tracked.runner.CurrentChatID)
	close(tracked.exited)
}

func (t *Table[X]) ExitAll(
	cause string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, tracked := range t.byRunner {
		t.noteCause(tracked, cause)
		tracked.exiting = true
	}
}

func (t *Table[X]) AwaitDormant(
	ctx context.Context,
	threadID string,
) (
	runner model.Runner,
	live bool,
	err error,
) {
	for {
		view, ok := t.View(threadID)
		if !ok {
			return model.Runner{}, false, nil
		}
		if !view.Exiting {
			return view.Runner, true, nil
		}
		select {
		case <-view.Exited:
		case <-ctx.Done():
			return model.Runner{}, false, ctx.Err()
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
) model.Phase {
	if _, live := t.ByThread(threadID); !live {
		return model.PhaseStarting
	}
	return model.PhaseSwitching
}

func (t *Table[X]) noteCause(
	tracked *entry[X],
	cause string,
) {
	if tracked.cause == "" {
		tracked.cause = cause
	}
}
