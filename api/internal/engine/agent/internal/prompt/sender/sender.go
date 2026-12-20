package sender

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type Sender struct {
	deps Deps
}

func New(
	deps Deps,
) *Sender {
	return &Sender{deps: deps}
}

func (s *Sender) Send(
	ctx context.Context,
	threadID string,
	text string,
	clientRequestID string,
) (
	submission.Submission,
	error,
) {
	held, ctx, err := s.deps.Holds.Acquire(ctx, threadID)
	if err != nil {
		return submission.Submission{}, fmt.Errorf("prompt: send: %w", err)
	}
	defer held.Release()
	return s.Held(ctx, held, threadID, text, clientRequestID, nil)
}

func (s *Sender) Held(
	ctx context.Context,
	held *lease.Hold,
	threadID string,
	text string,
	clientRequestID string,
	admit submission.Admit,
) (
	submission.Submission,
	error,
) {
	requestID, err := Normalise(text, clientRequestID)
	if err != nil {
		return submission.Submission{}, err
	}
	record, err := s.deps.Record(ctx, threadID)
	if err != nil {
		return submission.Submission{}, fmt.Errorf("prompt: send: thread: %w", err)
	}
	if _, _, err := s.settledRunner(ctx, held, threadID); err != nil {
		return submission.Submission{}, fmt.Errorf("prompt: send: %w", err)
	}
	if submission, done, err := s.deps.Replay(ctx, threadID, requestID, text); done {
		return submission, err
	}
	if admit != nil {
		if submission, handled, err := admit(record, requestID); handled || err != nil {
			return submission, err
		}
	}
	return s.deliver(ctx, held, record, requestID, text)
}
