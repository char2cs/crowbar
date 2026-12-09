package prompt

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func (p *Prompt) sendHeld(
	ctx context.Context,
	held *thread.LiveHold,
	threadID string,
	text string,
	clientRequestID string,
	admit Admit,
) (
	domain.AgentPromptSubmission,
	error,
) {
	requestID, err := normaliseRequest(text, clientRequestID)
	if err != nil {
		return domain.AgentPromptSubmission{}, err
	}
	record, err := p.deps.Records.Get(ctx, threadID)
	if err != nil {
		return domain.AgentPromptSubmission{}, fmt.Errorf("prompt: send: thread: %w", err)
	}
	if _, _, err := p.settledRunner(ctx, held, threadID); err != nil {
		return domain.AgentPromptSubmission{}, fmt.Errorf("prompt: send: %w", err)
	}
	if submission, done, err := p.replayPrior(ctx, threadID, requestID, text); done {
		return submission, err
	}
	if admit != nil {
		if submission, handled, err := admit(record, requestID); handled || err != nil {
			return submission, err
		}
	}
	return p.deliver(ctx, held, record, requestID, text)
}

func (p *Prompt) deliver(
	ctx context.Context,
	held *thread.LiveHold,
	record thread.Record,
	requestID string,
	text string,
) (
	domain.AgentPromptSubmission,
	error,
) {
	live, ok := p.deps.Runners.ByThread(record.ID)
	if !ok {
		return domain.AgentPromptSubmission{}, ErrSessionUnavailable
	}
	target, err := p.deps.Agents.Resolve(ctx, record.ID, live.ProviderID)
	if err != nil {
		return domain.AgentPromptSubmission{}, fmt.Errorf("prompt: send: resolve descriptor: %w", err)
	}
	sending := request{record: record, id: requestID, text: text, live: live, target: target}
	if submission, handled, err := p.sendTyped(ctx, sending); handled {
		return submission, err
	}
	if err := p.requireIdle(ctx, record.ID, live.ID); err != nil {
		return domain.AgentPromptSubmission{}, err
	}
	if err := p.requireNoPending(ctx, record.ID); err != nil {
		return domain.AgentPromptSubmission{}, err
	}
	if submission, handled, err := p.sendOverAPI(ctx, sending); handled {
		return submission, err
	}
	planned, err := p.resolveDelivery(ctx, record.ID, live.ProviderID, live, target.Descriptor)
	if err != nil {
		return domain.AgentPromptSubmission{}, err
	}
	return p.launchCarrying(ctx, held, sending, planned)
}

func (p *Prompt) settledRunner(
	ctx context.Context,
	held *thread.LiveHold,
	threadID string,
) (
	runner model.Runner,
	live bool,
	err error,
) {
	for {
		view, ok := p.deps.Settling.View(threadID)
		if !ok || !view.Exiting {
			return view.Runner, ok, nil
		}
		err = held.Outside(ctx, func() error {
			_, _, awaitErr := p.deps.Settling.AwaitDormant(ctx, threadID)
			return awaitErr
		})
		if err != nil {
			return model.Runner{}, false, err
		}
	}
}
