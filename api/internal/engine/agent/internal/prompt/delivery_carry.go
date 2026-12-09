package prompt

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/core/terminal"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func (p *Prompt) launchCarrying(
	ctx context.Context,
	held Held,
	sending request,
	planned delivery,
) (
	domain.AgentPromptSubmission,
	error,
) {
	threadID := sending.record.ID
	carrier := uuid.NewString()
	defer p.deps.Launches.BeginLaunch(carrier)()
	note, err := p.record(ctx, Entry{
		ThreadID: threadID, RequestID: sending.id, Text: sending.text,
		Delivery: ledger.DeliveryRestart, Carrier: carrier,
	})
	if err != nil {
		return domain.AgentPromptSubmission{}, err
	}
	planned, err = p.displaceForDelivery(ctx, held, sending, planned)
	if err != nil {
		return domain.AgentPromptSubmission{}, p.fail(ctx, threadID, sending.id, err)
	}
	runnerID, err := p.deps.Spawner.Spawn(ctx, threadID, planned.provider, SpawnInput{
		RunnerID:      carrier,
		Launch:        &planned.launch,
		FinalSteps:    planned.steps,
		Conversation:  planned.conversation,
		Resuming:      planned.contextResuming,
		PromptMessage: sending.text,
		MoveNote:      note,
		Selection:     planned.selection,
	})
	if err != nil {
		return domain.AgentPromptSubmission{}, p.fail(ctx, threadID, sending.id, spawnFailure(ctx, err))
	}
	return p.commitSpawn(ctx, threadID, sending.id, runnerID)
}

func spawnFailure(
	ctx context.Context,
	err error,
) error {
	switch {
	case errors.Is(err, terminal.ErrCommandNotFound):
		return fmt.Errorf("prompt: send: replacement spawn: %w", err)
	case errors.Is(err, ErrSpawnRefused):
		return ErrSessionLost
	}
	return uncertainOutcome(ctx, "replacement spawn", err)
}

func (p *Prompt) commitSpawn(
	ctx context.Context,
	threadID string,
	requestID string,
	runnerID string,
) (
	domain.AgentPromptSubmission,
	error,
) {
	spawned, ok := p.deps.Runners.ByRunner(runnerID)
	if !ok {
		return domain.AgentPromptSubmission{}, uncertainOutcome(ctx, "read replacement runner", thread.ErrNoLiveRunner)
	}
	result := domain.AgentPromptSubmission{RunnerID: runnerID, TerminalSessionID: spawned.TerminalSession}
	if result.TerminalSessionID == "" && !p.deps.API.Connected(runnerID) {
		missing := uncertainOutcome(ctx, "replacement delivery identity is missing", nil)
		return domain.AgentPromptSubmission{}, p.fail(ctx, threadID, requestID, missing)
	}
	return result, nil
}
