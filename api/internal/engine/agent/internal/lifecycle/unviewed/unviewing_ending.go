package unviewed

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"

	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type unviewingEnding struct {
	store      ledgerport.Ledger
	locks      exclusion.Locks
	live       table.Table[runnerexit.Exit]
	ender      RunnerEnder
	background presence.Background
	unviewed   ViewedState
	shown      ViewedState
	finished   func(ctx context.Context, threadID string) error
	unattended func(ctx context.Context, threadID string) bool
}

func NewUnviewing(
	store ledgerport.Ledger,
	locks exclusion.Locks,
	live table.Table[runnerexit.Exit],
	ender RunnerEnder,
	background presence.Background,
	unviewed ViewedState,
	finished func(ctx context.Context, threadID string) error,
	unattended func(ctx context.Context, threadID string) bool,
) Unviewing {
	return &unviewingEnding{
		store: store, locks: locks, live: live, ender: ender, background: background, unviewed: unviewed, finished: finished,
		shown: NewViewedState(), unattended: unattended,
	}
}

func (e *unviewingEnding) Viewed(
	threadID string,
) {
	e.shown.Add(threadID)
	e.unviewed.Remove(threadID)
}

func (e *unviewingEnding) Unviewed(
	ctx context.Context,
	threadID string,
) {
	e.shown.Remove(threadID)
	e.unviewed.Add(threadID)
	e.background.Run(ctx, func(ctx context.Context) {
		e.ending(ctx, threadID)
	})
}

func (e *unviewingEnding) Changed(
	threadID string,
	st ledger.State,
) {
	if !quiet.AtRest(st) || e.shown.Has(threadID) {
		return
	}
	e.background.Run(context.Background(), func(ctx context.Context) {
		e.ending(ctx, threadID)
	})
}

func (e *unviewingEnding) ending(
	ctx context.Context,
	threadID string,
) {
	if err := e.finished(ctx, threadID); err != nil {
		slog.WarnContext(ctx, "lifecycle: end an unviewed agent: await its work", "thread_id", threadID, "err", err)
		return
	}
	runner, retiring := e.decide(ctx, threadID)
	if !retiring {
		return
	}
	if err := e.ender.EndMarked(ctx, runner); err != nil {
		slog.WarnContext(ctx, "lifecycle: end an unviewed agent",
			"thread_id", threadID, "runner_id", runner.ID, "err", err)
	}
}

func (e *unviewingEnding) decide(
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
	if !e.leftAlone(ctx, threadID) {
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

func (e *unviewingEnding) leftAlone(
	ctx context.Context,
	threadID string,
) bool {
	if e.shown.Has(threadID) {
		return false
	}
	return e.unviewed.Has(threadID) || e.unattended(ctx, threadID)
}

func (e *unviewingEnding) atRest(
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
	return quiet.AtRest(st), nil
}
