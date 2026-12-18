package prompt

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
)

const apiTransport = "api"

type Delivery struct {
	provider        string
	descriptor      *mapping.AliasDescriptor
	outgoing        session.Runner
	selection       *modelselection.Chat
	steps           []spawn.Step
	launch          SessionLaunch
	conversation    string
	contextResuming bool
}

func (p *Prompt) resolveDelivery(
	ctx context.Context,
	threadID string,
	providerID string,
	live session.Runner,
	d *mapping.AliasDescriptor,
) (
	planned Delivery,
	err error,
) {
	launch, err := p.planLaunch(ctx, threadID, d)
	if err != nil {
		return Delivery{}, err
	}
	planned = Delivery{
		provider: providerID, descriptor: d, outgoing: live, launch: launch, contextResuming: launch.ResumeID != "",
	}
	if apiOnlyPrompts(d) {
		return p.withConversation(ctx, threadID, planned)
	}
	return p.resolveTerminalDelivery(ctx, threadID, planned)
}

func (p *Prompt) resolveTerminalDelivery(
	ctx context.Context,
	threadID string,
	planned Delivery,
) (
	resolved Delivery,
	err error,
) {
	d := planned.descriptor
	pick := p.deps.PromptPlans.FreshPromptSteps
	if planned.contextResuming {
		pick = p.deps.PromptPlans.ResumePromptSteps
	}
	steps, ok := pick(d)
	if !ok {
		return Delivery{}, ErrUnsupported
	}
	planned.steps = steps
	if err := p.requireRestart(ctx, threadID, planned.outgoing, d); err != nil {
		return Delivery{}, err
	}
	resolved, err = p.withConversation(ctx, threadID, planned)
	if err != nil {
		return Delivery{}, err
	}
	_, resumable := p.deps.SessionArgs.ResumeArg(d)
	unsupported := planned.contextResuming && !resumable
	if unsupported {
		return Delivery{}, ErrUnsupported
	}
	return resolved, nil
}

func (p *Prompt) withConversation(
	ctx context.Context,
	threadID string,
	planned Delivery,
) (
	Delivery,
	error,
) {
	leftAt, err := p.leftAt(ctx, threadID, planned.provider, planned.launch.ResumeID)
	if err != nil {
		return Delivery{}, err
	}
	turned, err := p.turnedSinceOutgoing(ctx, threadID, planned.provider, planned.outgoing)
	if err != nil {
		return Delivery{}, err
	}
	if turned {
		return planned, nil
	}
	conversation, err := p.assembleConversation(ctx, threadID, planned, leftAt)
	if err != nil {
		return Delivery{}, fmt.Errorf("prompt: send: assemble handoff: %w", err)
	}
	planned.conversation = conversation
	return planned, nil
}

func (p *Prompt) assembleConversation(
	ctx context.Context,
	threadID string,
	planned Delivery,
	leftAt time.Time,
) (
	string,
	error,
) {
	if planned.contextResuming {
		return p.deps.Handoffs.AssembleResumed(ctx, threadID, leftAt)
	}
	return p.deps.Handoffs.AssembleFresh(ctx, threadID)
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
		onSession := turn.Provider == providerID && turn.SessionID == sessionID
		if onSession && turn.At.After(at) {
			at = turn.At
		}
	}
	return at, nil
}

func (p *Prompt) turnedSinceOutgoing(
	ctx context.Context,
	threadID string,
	providerID string,
	outgoing session.Runner,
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
