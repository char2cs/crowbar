package lifecycle

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	threadbackground "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/background"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type UnviewedEnd struct {
	store      port.Ledger
	locks      *hold.Locks
	live       *RunnerLive
	ender      UnviewedEnder
	background *threadbackground.Background
	unviewed   *UnviewedSet
}

func NewUnviewedEnd(
	store port.Ledger,
	locks *hold.Locks,
	live *RunnerLive,
	ender UnviewedEnder,
	background *threadbackground.Background,
	unviewed *UnviewedSet,
) *UnviewedEnd {
	return &UnviewedEnd{
		store: store, locks: locks, live: live, ender: ender, background: background, unviewed: unviewed,
	}
}

func (e *UnviewedEnd) Viewed(
	threadID string,
) {
	e.unviewed.Remove(threadID)
}

func (e *UnviewedEnd) Unviewed(
	ctx context.Context,
	threadID string,
) {
	e.unviewed.Add(threadID)
	e.background.Run(ctx, func(ctx context.Context) {
		e.end(ctx, threadID)
	})
}

func (e *UnviewedEnd) Changed(
	threadID string,
	st transcript.AliasLedgerState,
) {
	if !AtRest(st) || !e.unviewed.Has(threadID) {
		return
	}
	e.background.Run(context.Background(), func(ctx context.Context) {
		e.end(ctx, threadID)
	})
}

func (e *UnviewedEnd) end(
	ctx context.Context,
	threadID string,
) {
	runner, retiring := e.decide(ctx, threadID)
	if !retiring {
		return
	}
	if err := e.ender.EndMarked(ctx, runner); err != nil {
		slog.WarnContext(ctx, "lifecycle: end an unviewed agent",
			"thread_id", threadID, "runner_id", runner.ID, "err", err)
	}
}

func (e *UnviewedEnd) decide(
	ctx context.Context,
	threadID string,
) (
	runner session.Runner,
	retiring bool,
) {
	unlock, err := e.locks.Lock(ctx, threadID)
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: end an unviewed agent: hold the thread", "thread_id", threadID, "err", err)
		return session.Runner{}, false
	}
	defer unlock()
	if !e.unviewed.Has(threadID) {
		return session.Runner{}, false
	}
	view, live := e.live.View(threadID)
	if !live || view.Exiting {
		e.unviewed.Remove(threadID)
		return session.Runner{}, false
	}
	rest, err := e.atRest(ctx, threadID)
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: end an unviewed agent", "thread_id", threadID, "err", err)
		return session.Runner{}, false
	}
	if !rest {
		return session.Runner{}, false
	}
	e.unviewed.Remove(threadID)
	if _, marked := e.ender.MarkEnding(view.Runner, exit.Unviewed); !marked {
		return session.Runner{}, false
	}
	return view.Runner, true
}

func (e *UnviewedEnd) atRest(
	ctx context.Context,
	threadID string,
) (
	rest bool,
	err error,
) {
	st, err := e.store.State(ctx, threadID)
	if err != nil {
		return false, fmt.Errorf("lifecycle: read thread %s: %w", threadID, err)
	}
	return AtRest(st), nil
}
