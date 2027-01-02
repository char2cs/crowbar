package carrier

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type carrying struct {
	deps Deps
}

func NewCarrier(
	deps Deps,
) Carrier {
	return &carrying{deps: deps}
}

func (c *carrying) Launch(
	ctx context.Context,
	held lease.Hold,
	sending submission.Request[*mapping.AliasDescriptor],
	planned modeldelivery.Plan[*mapping.AliasDescriptor],
) (
	submission.Submission,
	error,
) {
	sent, err := c.launch(ctx, held, sending, planned)
	if !errors.Is(err, submission.ErrSessionLost) {
		return sent, err
	}
	fresh, planErr := c.deps.Resolve(ctx, sending.Record.ID, planned.Provider, model.Runner{}, planned.Descriptor)
	if planErr != nil {
		return submission.Submission{}, planErr
	}
	if fresh.Resuming {
		return submission.Submission{}, err
	}
	fresh.Selection = planned.Selection
	return c.launch(ctx, held, sending, fresh)
}

func (c *carrying) launch(
	ctx context.Context,
	held lease.Hold,
	sending submission.Request[*mapping.AliasDescriptor],
	planned modeldelivery.Plan[*mapping.AliasDescriptor],
) (
	submission.Submission,
	error,
) {
	threadID := sending.Record.ID
	carrier := uuid.NewString()
	defer c.deps.BeginLaunch(carrier)()
	note, err := c.deps.Record(ctx, ledger.Entry{
		ThreadID: threadID, RequestID: sending.ID, Text: sending.Text,
		Delivery: prompt.DeliveryRestart, Carrier: carrier,
	})
	if err != nil {
		return submission.Submission{}, err
	}
	planned, err = c.deps.Displace(ctx, held, sending, planned)
	if err != nil {
		return submission.Submission{}, c.deps.Fail(ctx, threadID, sending.ID, err)
	}
	runnerID, err := c.deps.Spawn(ctx, threadID, planned.Provider, modeldelivery.SpawnInput{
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
		return submission.Submission{}, c.deps.Fail(ctx, threadID, sending.ID, spawnFailure(ctx, err))
	}
	return c.Commit(ctx, threadID, sending.ID, runnerID)
}

func (c *carrying) Commit(
	ctx context.Context,
	threadID string,
	requestID string,
	runnerID string,
) (
	result submission.Submission,
	err error,
) {
	spawned, ok := c.deps.ByRunner(runnerID)
	if !ok {
		return result, submission.Uncertain(ctx, "read replacement runner", record.ErrNoLiveRunner)
	}
	result = submission.Submission{RunnerID: runnerID, TerminalSessionID: spawned.TerminalSession}
	if result.TerminalSessionID == "" && !c.deps.Connected(runnerID) {
		missing := submission.Uncertain(ctx, "replacement delivery identity is missing", nil)
		return submission.Submission{}, c.deps.Fail(ctx, threadID, requestID, missing)
	}
	return result, nil
}

func spawnFailure(
	ctx context.Context,
	err error,
) error {
	var neverStarted *flow.NotStarted
	switch {
	case errors.As(err, &neverStarted):
		return fmt.Errorf("prompt: send: replacement spawn: %w", err)
	case errors.Is(err, supplier.ErrSessionRefused):
		return submission.ErrSessionLost
	}
	return submission.Uncertain(ctx, "replacement spawn", err)
}
