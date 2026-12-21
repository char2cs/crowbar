package move

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrunner "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	asynxmodels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Execute interface {
	Execute(
		ctx context.Context,
		threadID string,
	) (
		ran bool,
		err error,
	)
}

type execute struct {
	holds    lease.Holds
	store    port.Ledger
	live     table.Table[runlive.RunnerExit]
	ender    Ender
	prepares Prepares
	due      due.Emit
	applier  Applier
	touch    progress.Snapshots
}

func NewExecute(
	holds lease.Holds,
	store port.Ledger,
	live table.Table[runlive.RunnerExit],
	ender Ender,
	prepares Prepares,
	due due.Emit,
	applier Applier,
	touch progress.Snapshots,
) Execute {
	return &execute{
		holds: holds, store: store, live: live, ender: ender, prepares: prepares, due: due, applier: applier, touch: touch,
	}
}

func (e *execute) Execute(
	ctx context.Context,
	threadID string,
) (
	ran bool,
	err error,
) {
	ctx = context.WithoutCancel(ctx)
	hold, park, err := e.holds.Acquire(ctx, threadID)
	if err != nil {
		return false, fmt.Errorf("lifecycle: move: %w", err)
	}
	defer hold.Release()
	outside := func(wait func() error) error {
		return hold.Outside(park, wait)
	}
	move, ready, err := e.quiesce(ctx, outside, threadID)
	if err != nil || !ready {
		return false, err
	}
	defer e.touch.Touch(ctx, threadID)
	return e.settle(ctx, threadID, move)
}

func (e *execute) quiesce(
	ctx context.Context,
	outside func(wait func() error) error,
	threadID string,
) (
	move modelrunner.Move,
	ready bool,
	err error,
) {
	for {
		move, ready, err = e.pending(ctx, threadID)
		if err != nil || !ready {
			return modelrunner.Move{}, false, err
		}
		runner, live := e.live.ByThread(threadID)
		if !live {
			return move, true, nil
		}
		err = outside(func() error {
			return e.ender.Quit(ctx, runner, model.AgentExitRebound)
		})
		if err != nil {
			return modelrunner.Move{}, false, fmt.Errorf("lifecycle: move: end the CLI: %w", err)
		}
	}
}

func (e *execute) pending(
	ctx context.Context,
	threadID string,
) (
	move modelrunner.Move,
	ready bool,
	err error,
) {
	st, err := e.store.State(ctx, threadID)
	if err != nil {
		return modelrunner.Move{}, false, fmt.Errorf("lifecycle: move: %w", err)
	}
	move, ready = st.MoveReady()
	return move, ready, nil
}

func (e *execute) settle(
	ctx context.Context,
	threadID string,
	move modelrunner.Move,
) (
	ran bool,
	err error,
) {
	prepare := e.prepares.PrepareOf(move)
	if prepare != "" && move.Phase == modelrunner.MoveRequested {
		return true, e.due.Emit(ctx, threadID, move, prepare)
	}
	err = e.applier.ApplyMove(ctx, threadID, move.RequestID, move.Note)
	if errors.Is(err, ledger.ErrMoveWaits) || errors.Is(err, record.ErrMoveTargetBusy) {
		return false, nil
	}
	if err == nil {
		return true, nil
	}
	if errors.Is(err, asynxmodels.ErrShuttingDown) {
		return false, err
	}
	failed := e.applier.FailMove(ctx, threadID, move.RequestID, err.Error())
	return true, errors.Join(err, failed)
}
