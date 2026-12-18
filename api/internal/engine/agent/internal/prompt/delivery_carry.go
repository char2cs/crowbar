package prompt

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"

	"github.com/google/uuid"
)

func (p *Prompt) launchCarrying(
	ctx context.Context,
	held *hold.Hold,
	sending request,
	planned Delivery,
) (
	submission.Submission,
	error,
) {
	threadID := sending.record.ID
	carrier := uuid.NewString()
	defer p.deps.Launches.BeginLaunch(carrier)()
	note, err := p.record(ctx, Entry{
		ThreadID: threadID, RequestID: sending.id, Text: sending.text,
		Delivery: transcript.LedgerDeliveryRestart, Carrier: carrier,
	})
	if err != nil {
		return submission.Submission{}, err
	}
	planned, err = p.displaceForDelivery(ctx, held, sending, planned)
	if err != nil {
		return submission.Submission{}, p.fail(ctx, threadID, sending.id, err)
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
		return submission.Submission{}, p.fail(ctx, threadID, sending.id, spawnFailure(ctx, err))
	}
	return p.commitSpawn(ctx, threadID, sending.id, runnerID)
}

func spawnFailure(
	ctx context.Context,
	err error,
) error {
	switch {
	case errors.Is(err, port.ErrTerminalCommandNotFound):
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
	result submission.Submission,
	err error,
) {
	spawned, ok := p.deps.Runners.ByRunner(runnerID)
	if !ok {
		return result, uncertainOutcome(ctx, "read replacement runner", fault.ErrNoLiveRunner)
	}
	result = submission.Submission{RunnerID: runnerID, TerminalSessionID: spawned.TerminalSession}
	if result.TerminalSessionID == "" && !p.deps.API.Connected(runnerID) {
		missing := uncertainOutcome(ctx, "replacement delivery identity is missing", nil)
		return submission.Submission{}, p.fail(ctx, threadID, requestID, missing)
	}
	return result, nil
}
