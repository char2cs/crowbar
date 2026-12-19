package operation

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/finish"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lease"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/start"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func New(
	ctx context.Context,
	db *gorm.DB,
	clock fact.Clock,
) (
	reader Reader,
	starter Starter,
	progressor Progressor,
	settler Settler,
	dismisser Dismisser,
	err error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}
	repo := &operations{rows: rows, clock: clock}
	return repo, repo, repo, repo, repo, nil
}

func (r *operations) Get(
	ctx context.Context,
	id string,
) (
	*domainoperation.Operation,
	error,
) {
	return r.rows.ByID(ctx, id)
}

func (r *operations) Snapshot(
	ctx context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return r.rows.All(ctx)
}

func (r *operations) Open(
	ctx context.Context,
	kind domainoperation.Kind,
	space string,
) (
	[]domainoperation.Operation,
	error,
) {
	return r.rows.Open(ctx, kind, space)
}

func (r *operations) OpenOfThread(
	ctx context.Context,
	thread string,
) (
	[]domainoperation.Operation,
	error,
) {
	return r.rows.OpenOfThread(ctx, thread)
}

func (r *operations) CountExpired(
	ctx context.Context,
	now time.Time,
) (
	int,
	error,
) {
	return lease.CountExpired(ctx, r.rows, now)
}

func (r *operations) Start(
	ctx context.Context,
	spec fact.Spec,
) (
	domainoperation.Operation,
	error,
) {
	return start.Start(ctx, r.rows, r.clock, spec)
}

func (r *operations) Record(
	ctx context.Context,
	spec fact.Spec,
	cause error,
) (
	domainoperation.Operation,
	error,
) {
	return start.Record(ctx, r.rows, r.clock, spec, cause)
}

func (r *operations) Progress(
	ctx context.Context,
	id string,
	item domainoperation.Item,
) (
	domainoperation.Operation,
	error,
) {
	return finish.Progress(ctx, r.rows, r.clock, id, item)
}

func (r *operations) Finish(
	ctx context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	return finish.Finish(ctx, r.rows, r.clock, id)
}

func (r *operations) Fail(
	ctx context.Context,
	id string,
	cause error,
) (
	domainoperation.Operation,
	error,
) {
	return finish.Fail(ctx, r.rows, r.clock, id, cause)
}

func (r *operations) Cancel(
	ctx context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	return dismiss.Cancel(ctx, r.rows, r.clock, id)
}

func (r *operations) Dismiss(
	ctx context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	return dismiss.Dismiss(ctx, r.rows, r.clock, id)
}

func (r *operations) DismissFailed(
	ctx context.Context,
	kind domainoperation.Kind,
	subject fact.Subject,
) error {
	return dismiss.DismissFailed(ctx, r.rows, r.clock, kind, subject)
}

type operations struct {
	rows  store.Operations
	clock fact.Clock
}
