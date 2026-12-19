package carry

import (
	"context"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/entry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/request"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/settle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type Carrier struct {
	deps Deps
}

func NewCarrier(
	deps Deps,
) *Carrier {
	return &Carrier{deps: deps}
}

func (c *Carrier) Launch(
	ctx context.Context,
	held *hold.Hold,
	sending request.Request,
	planned delivery.Plan,
) (
	submission.Submission,
	error,
) {
	threadID := sending.Record.ID
	carrier := uuid.NewString()
	defer c.deps.Launches.BeginLaunch(carrier)()
	note, err := c.deps.Recorder.Record(ctx, entry.Entry{
		ThreadID: threadID, RequestID: sending.ID, Text: sending.Text,
		Delivery: transcript.LedgerDeliveryRestart, Carrier: carrier,
	})
	if err != nil {
		return submission.Submission{}, err
	}
	planned, err = c.deps.Displacer.Displace(ctx, held, sending, planned)
	if err != nil {
		return submission.Submission{}, c.deps.Settler.Fail(ctx, threadID, sending.ID, err)
	}
	runnerID, err := c.deps.Spawner.Spawn(ctx, threadID, planned.Provider, launch.SpawnInput{
		RunnerID:      carrier,
		Launch:        &planned.Launch,
		FinalSteps:    planned.Steps,
		Conversation:  planned.Conversation,
		Resuming:      planned.Resuming,
		PromptMessage: sending.Text,
		MoveNote:      note,
		Selection:     planned.Selection,
	})
	if err != nil {
		return submission.Submission{}, c.deps.Settler.Fail(ctx, threadID, sending.ID, spawnFailure(ctx, err))
	}
	return c.Commit(ctx, threadID, sending.ID, runnerID)
}

func (c *Carrier) Commit(
	ctx context.Context,
	threadID string,
	requestID string,
	runnerID string,
) (
	result submission.Submission,
	err error,
) {
	spawned, ok := c.deps.Runners.ByRunner(runnerID)
	if !ok {
		return result, settle.Uncertain(ctx, "read replacement runner", fault.ErrNoLiveRunner)
	}
	result = submission.Submission{RunnerID: runnerID, TerminalSessionID: spawned.TerminalSession}
	if result.TerminalSessionID == "" && !c.deps.API.Connected(runnerID) {
		missing := settle.Uncertain(ctx, "replacement delivery identity is missing", nil)
		return submission.Submission{}, c.deps.Settler.Fail(ctx, threadID, requestID, missing)
	}
	return result, nil
}
