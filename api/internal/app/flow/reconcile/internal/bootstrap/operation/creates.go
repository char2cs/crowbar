package operation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/operation/settlement"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/scope"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const unreadableIntent = "the operation holds an intent that cannot be read"

var errNoIntent = problem.New(problem.Unprocessable, "the operation holds no intent")

type creates struct {
	settling settling
	threads  settlement.BootOpThreads
	setup    settlement.BootOpSetup
	minter   interface {
		Create(
			ctx context.Context,
			spec agent.ThreadSpec,
		) (
			agent.Thread,
			error,
		)
		Fail(
			ctx context.Context,
			id string,
			reason string,
		) (
			agent.Thread,
			error,
		)
	}
}

func (c creates) settle(
	ctx context.Context,
	operations []domainoperation.Operation,
) error {
	var failures []error
	for _, op := range operations {
		failures = append(failures, c.restore(ctx, op))
	}
	return errors.Join(failures...)
}

func (c creates) restore(
	ctx context.Context,
	op domainoperation.Operation,
) error {
	held, err := c.threads.Get(ctx, op.Thread.String())
	if err == nil {
		return c.finishStarted(ctx, op, held)
	}
	if problem.CodeOf(err) != problem.NotFound {
		return fmt.Errorf("reconcile: operations %s: read thread %s: %w", op.ID, op.Thread, err)
	}
	err = c.create(ctx, op)
	if problem.Refused(err) {
		return c.settling.reject(ctx, op, err)
	}
	if err != nil {
		return fmt.Errorf("reconcile: operations %s: create thread %s: %w", op.ID, op.Thread, err)
	}
	if _, err := c.minter.Fail(ctx, op.Thread.String(), scope.RestartReason); err != nil {
		return fmt.Errorf("reconcile: operations %s: fail thread %s: %w", op.ID, op.Thread, err)
	}
	return nil
}

func (c creates) create(
	ctx context.Context,
	op domainoperation.Operation,
) error {
	spec, err := threadSpecOf(op)
	if err != nil {
		return err
	}
	_, err = c.minter.Create(ctx, spec)
	return err
}

func (c creates) finishStarted(
	ctx context.Context,
	op domainoperation.Operation,
	held agent.Thread,
) error {
	if op.State == domainoperation.Failed {
		return nil
	}
	started, err := c.started(ctx, op, held)
	if err != nil || !started {
		return err
	}
	return c.settling.finish(ctx, op.ID)
}

func (c creates) started(
	ctx context.Context,
	op domainoperation.Operation,
	held agent.Thread,
) (
	bool,
	error,
) {
	if domainthread.Started(held.State) {
		return true, nil
	}
	started, err := c.setup.Restore(ctx, op, held)
	if err != nil {
		return false, fmt.Errorf("reconcile: operations %s: complete the setup of %s: %w", op.ID, op.Thread, err)
	}
	return started, nil
}

func threadSpecOf(
	op domainoperation.Operation,
) (
	spec agent.ThreadSpec,
	err error,
) {
	if op.Action == nil {
		return agent.ThreadSpec{}, errNoIntent
	}
	var intent bootIntent
	if err := json.Unmarshal(op.Action.Values, &intent); err != nil {
		return agent.ThreadSpec{}, &problem.Error{Code: problem.Unprocessable, Message: unreadableIntent, Err: err}
	}
	return agent.ThreadSpec{
		ID:              op.Thread.String(),
		SpaceID:         op.Space,
		Folder:          intent.Folder,
		ParentThread:    intent.ParentThread,
		Prompt:          intent.Prompt,
		PromptID:        intent.PromptID,
		ProviderID:      intent.Provider,
		Model:           intent.Model,
		Effort:          intent.Effort,
		PermissionLevel: intent.PermissionLevel,
		Surface:         intent.Surface,
	}, nil
}
