package sender

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type courier struct {
	deps Deps
}

func New(
	deps Deps,
) Sender {
	return &courier{deps: deps}
}

func (s *courier) Send(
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

func (s *courier) Held(
	ctx context.Context,
	held lease.Hold,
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
	if replayed, done, err := s.deps.Replay(ctx, threadID, requestID, text); done {
		return replayed, err
	}
	if err := modelrecord.RequireNotFailed(record); err != nil {
		return submission.Submission{}, fmt.Errorf("prompt: send: %w", err)
	}
	if admit != nil {
		if admitted, handled, err := admit(record, requestID); handled || err != nil {
			return admitted, err
		}
	}
	if err := s.requireFolder(record); err != nil {
		return submission.Submission{}, fmt.Errorf("prompt: send: %w", err)
	}
	return s.deliver(ctx, held, record, requestID, text)
}

func (s *courier) requireFolder(
	record modelrecord.Record,
) error {
	if record.Cwd == "" {
		return nil
	}
	return s.deps.RequireFolder(record.Cwd)
}

func (s *courier) deliver(
	ctx context.Context,
	held lease.Hold,
	record modelrecord.Record,
	requestID string,
	text string,
) (
	submission.Submission,
	error,
) {
	live, ok := s.deps.ByThread(record.ID)
	if !ok {
		return submission.Submission{}, submission.ErrSessionUnavailable
	}
	target, err := s.deps.Target(ctx, record.ID, live.ProviderID)
	if err != nil {
		return submission.Submission{}, fmt.Errorf("prompt: send: resolve descriptor: %w", err)
	}
	sending := submission.Request[*mapping.AliasDescriptor]{Record: record, ID: requestID, Text: text, Live: live, Target: target}
	if sent, handled, err := s.deps.SendTyped(ctx, sending); handled {
		return sent, err
	}
	if err := s.deps.RequireIdle(ctx, record.ID, live.ID); err != nil {
		return submission.Submission{}, err
	}
	if err := s.deps.RequireNoPending(ctx, record.ID); err != nil {
		return submission.Submission{}, err
	}
	sent, handled, err := s.deps.SendRelay(ctx, sending)
	if errors.Is(err, submission.ErrSessionLost) {
		return s.redeliver(ctx, held, sending)
	}
	if handled {
		return sent, err
	}
	planned, err := s.deps.Resolve(ctx, record.ID, live.ProviderID, live, target.Descriptor)
	if err != nil {
		return submission.Submission{}, err
	}
	return s.deps.Launch(ctx, held, sending, planned)
}

func (s *courier) redeliver(
	ctx context.Context,
	held lease.Hold,
	sending submission.Request[*mapping.AliasDescriptor],
) (
	submission.Submission,
	error,
) {
	threadID := sending.Record.ID
	err := held.Outside(ctx, func() error { return s.deps.QuitOutgoing(ctx, threadID) })
	if err != nil {
		return submission.Submission{}, fmt.Errorf("prompt: send: %w", err)
	}
	planned, err := s.deps.Resolve(ctx, threadID, sending.Live.ProviderID, model.Runner{}, sending.Target.Descriptor)
	if err != nil {
		return submission.Submission{}, err
	}
	return s.deps.Launch(ctx, held, sending, planned)
}

func (s *courier) settledRunner(
	ctx context.Context,
	held lease.Hold,
	threadID string,
) (
	runner model.Runner,
	live bool,
	err error,
) {
	for {
		view, ok := s.deps.View(threadID)
		if !ok || !view.Exiting {
			return view.Runner, ok, nil
		}
		err = held.Outside(ctx, func() error {
			_, _, awaitErr := s.deps.AwaitDormant(ctx, threadID)
			return awaitErr
		})
		if err != nil {
			return model.Runner{}, false, err
		}
	}
}
