package lifecycle

import (
	"context"
	"errors"
	"fmt"

	asynxmodels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	threadhold "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type MoveExecute struct {
	holds    *threadhold.Holds
	store    port.Ledger
	live     *RunnerLive
	ender    MoveEnder
	prepares MovePrepares
	due      *DueEmit
	applier  MoveApplier
	touch    phase.Snapshots
}

func NewMoveExecute(
	holds *threadhold.Holds,
	store port.Ledger,
	live *RunnerLive,
	ender MoveEnder,
	prepares MovePrepares,
	due *DueEmit,
	applier MoveApplier,
	touch phase.Snapshots,
) *MoveExecute {
	return &MoveExecute{
		holds: holds, store: store, live: live, ender: ender, prepares: prepares, due: due, applier: applier, touch: touch,
	}
}

func (e *MoveExecute) Execute(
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

func (e *MoveExecute) quiesce(
	ctx context.Context,
	outside func(wait func() error) error,
	threadID string,
) (
	move transcript.AliasLedgerMove,
	ready bool,
	err error,
) {
	for {
		move, ready, err = e.pending(ctx, threadID)
		if err != nil || !ready {
			return transcript.AliasLedgerMove{}, false, err
		}
		runner, live := e.live.ByThread(threadID)
		if !live {
			return move, true, nil
		}
		err = outside(func() error {
			return e.ender.Quit(ctx, runner, exit.Rebound)
		})
		if err != nil {
			return transcript.AliasLedgerMove{}, false, fmt.Errorf("lifecycle: move: end the CLI: %w", err)
		}
	}
}

func (e *MoveExecute) pending(
	ctx context.Context,
	threadID string,
) (
	move transcript.AliasLedgerMove,
	ready bool,
	err error,
) {
	st, err := e.store.State(ctx, threadID)
	if err != nil {
		return transcript.AliasLedgerMove{}, false, fmt.Errorf("lifecycle: move: %w", err)
	}
	move, ready = st.MoveReady()
	return move, ready, nil
}

func (e *MoveExecute) settle(
	ctx context.Context,
	threadID string,
	move transcript.AliasLedgerMove,
) (
	ran bool,
	err error,
) {
	prepare := e.prepares.PrepareOf(move)
	if prepare != "" && move.Phase == transcript.LedgerMoveRequested {
		return true, e.due.Emit(ctx, threadID, move, prepare)
	}
	err = e.applier.ApplyMove(ctx, threadID, move.RequestID, move.Note)
	if errors.Is(err, transcript.ErrMoveWaits) || errors.Is(err, fault.ErrMoveTargetBusy) {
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
