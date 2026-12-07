package operation

import (
	"context"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func New(
	ctx context.Context,
	db *gorm.DB,
	clock Clock,
) (
	repo *Repository,
	err error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, err
	}
	return &Repository{rows: rows, clock: clock}, nil
}

func (r *Repository) Get(
	ctx context.Context,
	id string,
) (
	*domainoperation.Operation,
	error,
) {
	return r.rows.ByID(ctx, id)
}

func (r *Repository) Snapshot(
	ctx context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return r.rows.All(ctx)
}

func (r *Repository) Start(
	ctx context.Context,
	spec Spec,
) (
	domainoperation.Operation,
	error,
) {
	return command.Start(ctx, r.rows, r.clock, spec)
}

func (r *Repository) Record(
	ctx context.Context,
	spec Spec,
	cause error,
) (
	domainoperation.Operation,
	error,
) {
	return command.Record(ctx, r.rows, r.clock, spec, cause)
}

func (r *Repository) Progress(
	ctx context.Context,
	id string,
	item domainoperation.Item,
) (
	domainoperation.Operation,
	error,
) {
	return command.Progress(ctx, r.rows, r.clock, id, item)
}

func (r *Repository) Finish(
	ctx context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	return command.Finish(ctx, r.rows, r.clock, id)
}

func (r *Repository) Fail(
	ctx context.Context,
	id string,
	cause error,
) (
	domainoperation.Operation,
	error,
) {
	return command.Fail(ctx, r.rows, r.clock, id, cause)
}

func (r *Repository) Cancel(
	ctx context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	return command.Cancel(ctx, r.rows, r.clock, id)
}

func (r *Repository) Dismiss(
	ctx context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	return command.Dismiss(ctx, r.rows, r.clock, id)
}

func (r *Repository) DismissFailed(
	ctx context.Context,
	kind domainoperation.Kind,
	subject Subject,
) error {
	return command.DismissFailed(ctx, r.rows, r.clock, kind, subject)
}
