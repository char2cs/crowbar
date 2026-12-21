package unviewed

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type End interface {
	Viewed(
		threadID string,
	)
	Unviewed(
		ctx context.Context,
		threadID string,
	)
	Changed(
		threadID string,
		st ledger.State,
	)
}

type end struct {
	store      port.Ledger
	locks      exclusion.Locks
	live       table.Table[runlive.RunnerExit]
	ender      Ender
	background presence.Background
	unviewed   Set
}

func NewEnd(
	store port.Ledger,
	locks exclusion.Locks,
	live table.Table[runlive.RunnerExit],
	ender Ender,
	background presence.Background,
	unviewed Set,
) End {
	return &end{
		store: store, locks: locks, live: live, ender: ender, background: background, unviewed: unviewed,
	}
}

func (e *end) Viewed(
	threadID string,
) {
	e.unviewed.Remove(threadID)
}

func (e *end) Unviewed(
	ctx context.Context,
	threadID string,
) {
	e.unviewed.Add(threadID)
	e.background.Run(ctx, func(ctx context.Context) {
		e.end(ctx, threadID)
	})
}

func (e *end) Changed(
	threadID string,
	st ledger.State,
) {
	if !AtRest(st) || !e.unviewed.Has(threadID) {
		return
	}
	e.background.Run(context.Background(), func(ctx context.Context) {
		e.end(ctx, threadID)
	})
}

func (e *end) end(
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

func (e *end) decide(
	ctx context.Context,
	threadID string,
) (
	runner model.Runner,
	retiring bool,
) {
	unlock, err := e.locks.Lock(ctx, threadID)
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: end an unviewed agent: hold the thread", "thread_id", threadID, "err", err)
		return model.Runner{}, false
	}
	defer unlock()
	if !e.unviewed.Has(threadID) {
		return model.Runner{}, false
	}
	view, live := e.live.View(threadID)
	if !live || view.Exiting {
		e.unviewed.Remove(threadID)
		return model.Runner{}, false
	}
	rest, err := e.atRest(ctx, threadID)
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: end an unviewed agent", "thread_id", threadID, "err", err)
		return model.Runner{}, false
	}
	if !rest {
		return model.Runner{}, false
	}
	e.unviewed.Remove(threadID)
	if _, marked := e.ender.MarkEnding(view.Runner, model.AgentExitUnviewed); !marked {
		return model.Runner{}, false
	}
	return view.Runner, true
}

func (e *end) atRest(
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
