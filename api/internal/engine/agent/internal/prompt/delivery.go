package prompt

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

const apiTransport = "api"

type delivery struct {
	provider        string
	descriptor      *descriptor.Descriptor
	outgoing        model.Runner
	selection       *domain.ChatSelection
	steps           []spawn.Step
	launch          SessionLaunch
	conversation    string
	contextResuming bool
}

func (p *Prompt) resolveDelivery(
	ctx context.Context,
	threadID string,
	providerID string,
	live model.Runner,
	d *descriptor.Descriptor,
) (
	delivery,
	error,
) {
	launch, err := p.planLaunch(ctx, threadID, d)
	if err != nil {
		return delivery{}, err
	}
	resuming := launch.ResumeID != ""
	apiOnly := apiOnlyPrompts(d)
	steps, err := deliverySteps(d, resuming, apiOnly)
	if err != nil {
		return delivery{}, err
	}
	if !apiOnly {
		if err := p.requireRestart(ctx, threadID, live, d); err != nil {
			return delivery{}, err
		}
	}
	planned := delivery{
		provider: providerID, descriptor: d, outgoing: live, steps: steps, launch: launch, contextResuming: resuming,
	}
	planned, err = p.withConversation(ctx, threadID, planned)
	if err != nil {
		return delivery{}, err
	}
	if _, resumable := spawn.ResumeArg(d); resuming && !apiOnly && !resumable {
		return delivery{}, ErrUnsupported
	}
	return planned, nil
}

func (p *Prompt) withConversation(
	ctx context.Context,
	threadID string,
	planned delivery,
) (
	delivery,
	error,
) {
	leftAt, err := p.leftAt(ctx, threadID, planned.provider, planned.launch.ResumeID)
	if err != nil {
		return delivery{}, err
	}
	turned, err := p.turnedSinceOutgoing(ctx, threadID, planned.provider, planned.outgoing)
	if err != nil || turned {
		return planned, err
	}
	conversation, err := p.deps.Handoffs.AssembleConversation(ctx, threadID, planned.contextResuming, leftAt)
	if err != nil {
		return delivery{}, fmt.Errorf("prompt: send: assemble handoff: %w", err)
	}
	planned.conversation = conversation
	return planned, nil
}

func deliverySteps(
	d *descriptor.Descriptor,
	resuming bool,
	apiOnly bool,
) (
	[]spawn.Step,
	error,
) {
	if apiOnly {
		return nil, nil
	}
	pick := spawn.FreshPromptSteps
	if resuming {
		pick = spawn.ResumePromptSteps
	}
	steps, ok := pick(d)
	if !ok {
		return nil, ErrUnsupported
	}
	return steps, nil
}

func apiOnlyPrompts(
	d *descriptor.Descriptor,
) bool {
	return d.Runtime.Transport == apiTransport && d.Presentation.PromptSubmit == nil
}

func (p *Prompt) leftAt(
	ctx context.Context,
	threadID string,
	providerID string,
	sessionID string,
) (
	at time.Time,
	err error,
) {
	if sessionID == "" {
		return time.Time{}, nil
	}
	turns, err := p.deps.Handoffs.Turns(ctx, threadID)
	if err != nil {
		return time.Time{}, fmt.Errorf("prompt: last turn on the session: %w", err)
	}
	for _, turn := range turns {
		if turn.Provider == providerID && turn.SessionID == sessionID && turn.At.After(at) {
			at = turn.At
		}
	}
	return at, nil
}

func (p *Prompt) turnedSinceOutgoing(
	ctx context.Context,
	threadID string,
	providerID string,
	outgoing model.Runner,
) (
	bool,
	error,
) {
	if outgoing.ID == "" || outgoing.ProviderID != providerID {
		return false, nil
	}
	st, err := p.deps.Ledger.State(ctx, threadID)
	if err != nil {
		return false, fmt.Errorf("prompt: send: check live runner history: %w", err)
	}
	_, turned := st.RunnerTurn(outgoing.ID)
	return turned, nil
}
