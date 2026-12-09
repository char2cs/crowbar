package prompt

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

const apiTransport = "api"

type delivery struct {
	provider        string
	descriptor      *mapping.AliasDescriptor
	outgoing        model.Runner
	selection       *model.ChatSelection
	steps           []model.SpawnStep
	launch          SessionLaunch
	conversation    string
	contextResuming bool
}

func (p *Prompt) resolveDelivery(
	ctx context.Context,
	threadID string,
	providerID string,
	live model.Runner,
	d *mapping.AliasDescriptor,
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
	steps, err := p.deliverySteps(d, resuming, apiOnly)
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
	if _, resumable := p.deps.Plans.ResumeArg(d); resuming && !apiOnly && !resumable {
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
	conversation, err := p.assemble(ctx, threadID, planned.contextResuming, leftAt)
	if err != nil {
		return delivery{}, fmt.Errorf("prompt: send: assemble handoff: %w", err)
	}
	planned.conversation = conversation
	return planned, nil
}

func (p *Prompt) assemble(
	ctx context.Context,
	threadID string,
	resuming bool,
	leftAt time.Time,
) (
	string,
	error,
) {
	if resuming {
		return p.deps.Handoffs.AssembleResumed(ctx, threadID, leftAt)
	}
	return p.deps.Handoffs.AssembleFresh(ctx, threadID)
}

func (p *Prompt) deliverySteps(
	d *mapping.AliasDescriptor,
	resuming bool,
	apiOnly bool,
) (
	[]model.SpawnStep,
	error,
) {
	if apiOnly {
		return nil, nil
	}
	pick := p.deps.Plans.FreshPromptSteps
	if resuming {
		pick = p.deps.Plans.ResumePromptSteps
	}
	steps, ok := pick(d)
	if !ok {
		return nil, ErrUnsupported
	}
	return steps, nil
}

func apiOnlyPrompts(
	d *mapping.AliasDescriptor,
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
