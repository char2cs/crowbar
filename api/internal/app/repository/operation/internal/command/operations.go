package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/finish"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/start"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func (r *Operations) Get(
	ctx context.Context,
	id string,
) (
	*domainoperation.Operation,
	error,
) {
	return r.rows.ByID(ctx, id)
}

func (r *Operations) Snapshot(
	ctx context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return r.rows.All(ctx)
}

func (r *Operations) Open(
	ctx context.Context,
	kind domainoperation.Kind,
	space string,
) (
	[]domainoperation.Operation,
	error,
) {
	return r.rows.Open(ctx, kind, space)
}

func (r *Operations) Start(
	ctx context.Context,
	spec fact.Spec,
) (
	domainoperation.Operation,
	error,
) {
	return start.Start(ctx, r.rows, r.clock, spec)
}

func (r *Operations) Record(
	ctx context.Context,
	spec fact.Spec,
	cause error,
) (
	domainoperation.Operation,
	error,
) {
	return start.Record(ctx, r.rows, r.clock, spec, cause)
}

func (r *Operations) Progress(
	ctx context.Context,
	id string,
	item domainoperation.Item,
) (
	domainoperation.Operation,
	error,
) {
	return finish.Progress(ctx, r.rows, r.clock, id, item)
}

func (r *Operations) Finish(
	ctx context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	return finish.Finish(ctx, r.rows, r.clock, id)
}

func (r *Operations) Fail(
	ctx context.Context,
	id string,
	cause error,
) (
	domainoperation.Operation,
	error,
) {
	return finish.Fail(ctx, r.rows, r.clock, id, cause)
}

func (r *Operations) Refuse(
	ctx context.Context,
	id string,
	cause error,
) (
	domainoperation.Operation,
	error,
) {
	return finish.Refuse(ctx, r.rows, r.clock, id, cause)
}

func (r *Operations) Cancel(
	ctx context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	return dismiss.Cancel(ctx, r.rows, r.clock, id)
}

func (r *Operations) Reject(
	ctx context.Context,
	id string,
	cause error,
) (
	domainoperation.Operation,
	error,
) {
	return dismiss.Reject(ctx, r.rows, r.clock, id, cause)
}

func (r *Operations) Dismiss(
	ctx context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	return dismiss.Dismiss(ctx, r.rows, r.clock, id)
}

func (r *Operations) DismissFailed(
	ctx context.Context,
	kind domainoperation.Kind,
	subject fact.Subject,
) error {
	return dismiss.Failed(ctx, r.rows, r.clock, kind, subject)
}

type Operations struct {
	rows  store.Operations
	clock fact.Clock
}

func NewOperations(
	rows store.Operations,
	clock fact.Clock,
) *Operations {
	return &Operations{rows: rows, clock: clock}
}
