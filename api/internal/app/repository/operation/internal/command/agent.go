package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/query"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/start"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Agent struct {
	rows  store.Operations
	clock fact.Clock
}

func (a *Agent) OpenCreates(
	ctx context.Context,
) (
	[]string,
	error,
) {
	return query.OpenCreates(ctx, a.rows)
}

func (a *Agent) Fail(
	ctx context.Context,
	kind domainoperation.Kind,
	label string,
	thread domainthread.ID,
	cause error,
) error {
	_, err := start.Record(ctx, a.rows, a.clock, fact.Spec{
		Kind:    kind,
		Label:   label,
		Subject: fact.Subject{Thread: thread},
	}, cause)
	return err
}

func (a *Agent) Failing(
	ctx context.Context,
	kind domainoperation.Kind,
) (
	[]domainthread.ID,
	error,
) {
	retryable, err := a.rows.Retryable(ctx, kind, "")
	if err != nil {
		return nil, err
	}
	var failing []domainthread.ID
	for _, op := range retryable {
		if op.Thread != "" && !op.Dismissed {
			failing = append(failing, op.Thread)
		}
	}
	return failing, nil
}

func (a *Agent) Dismiss(
	ctx context.Context,
	kind domainoperation.Kind,
	thread domainthread.ID,
) error {
	return dismiss.Failed(ctx, a.rows, a.clock, kind, fact.Subject{Thread: thread})
}

func NewAgent(
	rows store.Operations,
	clock fact.Clock,
) *Agent {
	return &Agent{rows: rows, clock: clock}
}
