package queue

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	ledgerqueue "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/queue"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

type queuing struct {
	deps Deps
}

func New(
	deps Deps,
) Queue {
	return &queuing{deps: deps}
}

func (q *queuing) Send(
	ctx context.Context,
	threadID string,
	text string,
	clientRequestID string,
	providerID string,
	chosen *selection.Chat,
) (
	submission.Submission,
	error,
) {
	requestID, err := q.deps.Normalise(text, clientRequestID)
	if err != nil {
		return submission.Submission{}, err
	}
	message := ledgerqueue.Message{
		RequestID: requestID, Text: text, Provider: providerID, Choice: choiceOf(chosen),
		RetryOf: submission.RetryOf(ctx), Person: submission.FromPerson(ctx),
	}
	waits, err := q.mustWait(ctx, threadID, requestID)
	if err != nil {
		return submission.Submission{}, err
	}
	if waits {
		return submission.Submission{}, q.add(ctx, threadID, message)
	}
	sent, err := q.deps.Deliver(ctx, threadID, text, requestID, providerID, chosen)
	if !busy(err) {
		return sent, err
	}
	return submission.Submission{}, q.add(ctx, threadID, message)
}

func (q *queuing) mustWait(
	ctx context.Context,
	threadID string,
	requestID string,
) (
	waits bool,
	err error,
) {
	st, err := q.deps.Ledger.State(ctx, threadID)
	if err != nil {
		return false, fmt.Errorf("prompt: queue: %w", err)
	}
	if _, known := st.Receipt(requestID); known {
		return false, nil
	}
	found, err := q.deps.Record(ctx, threadID)
	if err != nil {
		return false, fmt.Errorf("prompt: queue: thread: %w", err)
	}
	if record.StateOf(found) == record.StatePending {
		return true, nil
	}
	if err := record.RequireNotFailed(found); err != nil {
		return false, fmt.Errorf("prompt: queue: %w", err)
	}
	if behind(st, requestID) || q.deps.AtTerminal(threadID) {
		return true, nil
	}
	err = q.deps.RequireAccepting(ctx, threadID)
	if busy(err) {
		return true, nil
	}
	return false, err
}

func (q *queuing) add(
	ctx context.Context,
	threadID string,
	message ledgerqueue.Message,
) error {
	if _, err := q.deps.Record(ctx, threadID); err != nil {
		return fmt.Errorf("prompt: queue: thread: %w", err)
	}
	_, _, err := q.deps.Ledger.Do(ctx, threadID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return added(st, message)
	})
	if err != nil {
		return fmt.Errorf("prompt: queue: %w", err)
	}
	return nil
}

func behind(
	st ledger.State,
	requestID string,
) bool {
	queue := st.Queue()
	_, held := queue.Held()
	_, queued := queue.Of(requestID)
	repeated := queued || queue.IsWithdrawn(requestID)
	return repeated || (len(queue.Waiting()) > 0 && !held)
}

func added(
	st ledger.State,
	message ledgerqueue.Message,
) (
	[]ledger.Row,
	error,
) {
	prior, queued := st.Queue().Of(message.RequestID)
	if queued && prior.Text == message.Text {
		return nil, nil
	}
	_, sent := st.Receipt(message.RequestID)
	used := queued || sent
	if used || st.Queue().IsWithdrawn(message.RequestID) {
		return nil, submission.ErrRequestIDConflict
	}
	return ledgerqueue.Add(message)
}

func busy(
	err error,
) bool {
	return errors.Is(err, submission.ErrBusy) || errors.Is(err, submission.ErrMoving)
}

func choiceOf(
	chosen *selection.Chat,
) *ledgerqueue.Choice {
	if chosen == nil {
		return nil
	}
	return &ledgerqueue.Choice{Model: chosen.Model, Effort: chosen.Effort}
}
