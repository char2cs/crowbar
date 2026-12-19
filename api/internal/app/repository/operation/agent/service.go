package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/query"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/start"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type agentService struct {
	rows  store.Operations
	clock fact.Clock
}

func (a *agentService) OpenCreates(
	ctx context.Context,
) (
	[]string,
	error,
) {
	return query.OpenCreates(ctx, a.rows)
}

func (a *agentService) Fail(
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

func (a *agentService) Dismiss(
	ctx context.Context,
	kind domainoperation.Kind,
	thread domainthread.ID,
) error {
	return dismiss.DismissFailed(ctx, a.rows, a.clock, kind, fact.Subject{Thread: thread})
}
