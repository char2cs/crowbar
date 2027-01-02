package queue

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	ledgerqueue "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/queue"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

func (q *queuing) Drain(
	ctx context.Context,
	threadID string,
) (
	sent bool,
	err error,
) {
	st, err := q.deps.Ledger.State(ctx, threadID)
	if err != nil {
		return false, fmt.Errorf("prompt: queue: %w", err)
	}
	next, ready := st.QueueReady()
	if !ready {
		return false, nil
	}
	found, err := q.deps.Record(ctx, threadID)
	if err != nil {
		return false, fmt.Errorf("prompt: queue: thread: %w", err)
	}
	isStarted := record.StateOf(found) == record.StateReady
	isAtTerminal := found.Surface == model.SurfaceTerminal || q.deps.AtTerminal(threadID)
	if !isStarted || isAtTerminal {
		return false, nil
	}
	_, err = q.deps.Deliver(asSent(ctx, next), threadID, next.Text, next.RequestID, next.Provider, chosenIn(next))
	if err != nil {
		return false, errors.Join(err, q.stop(ctx, threadID, next, err))
	}
	return true, nil
}

func (q *queuing) stop(
	ctx context.Context,
	threadID string,
	failed ledgerqueue.Message,
	cause error,
) error {
	if errors.Is(cause, submission.ErrRequestIDConflict) {
		return nil
	}
	hold := holdFor(ctx, cause)
	_, _, err := q.deps.Ledger.Do(context.WithoutCancel(ctx), threadID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		if _, queued := st.Queue().Of(failed.RequestID); queued {
			return holdQueued(st, failed.RequestID, hold, cause)
		}
		return putBack(st, failed, hold)
	})
	if err != nil {
		return fmt.Errorf("prompt: queue: hold: %w", err)
	}
	return nil
}

func holdQueued(
	st ledger.State,
	requestID string,
	hold ledgerqueue.Hold,
	cause error,
) (
	[]ledger.Row,
	error,
) {
	if _, ready := st.QueueReady(); busy(cause) && !ready {
		return nil, nil
	}
	hold.RequestID = requestID
	return ledgerqueue.Stop(hold)
}

func putBack(
	st ledger.State,
	failed ledgerqueue.Message,
	hold ledgerqueue.Hold,
) (
	[]ledger.Row,
	error,
) {
	receipt, recorded := st.Receipt(failed.RequestID)
	if !recorded || !receipt.Failed() {
		return nil, nil
	}
	failed.RetryOf, failed.RequestID, failed.First = failed.RequestID, uuid.NewString(), true
	hold.RequestID = failed.RequestID
	rows, err := ledgerqueue.Add(failed)
	if err != nil {
		return nil, err
	}
	held, err := ledgerqueue.Stop(hold)
	return append(rows, held...), err
}

func holdFor(
	ctx context.Context,
	cause error,
) ledgerqueue.Hold {
	if ctx.Err() != nil {
		return ledgerqueue.Hold{Reason: prompt.ReasonDaemonRestart}
	}
	if errors.Is(cause, record.ErrStopped) {
		return ledgerqueue.Hold{Reason: prompt.ReasonStopped}
	}
	said, _ := problem.Said(cause)
	return ledgerqueue.Hold{Reason: string(problem.CodeOf(cause)), Detail: said}
}

func asSent(
	ctx context.Context,
	message ledgerqueue.Message,
) context.Context {
	if message.Person {
		ctx = submission.WithPerson(ctx)
	}
	return submission.WithRetryOf(ctx, message.RetryOf)
}

func chosenIn(
	message ledgerqueue.Message,
) *selection.Chat {
	if message.Choice == nil {
		return nil
	}
	return &selection.Chat{Model: message.Choice.Model, Effort: message.Choice.Effort}
}
