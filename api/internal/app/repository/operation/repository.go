package operation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Reader interface {
	Get(
		ctx context.Context,
		id string,
	) (
		*domainoperation.Operation,
		error,
	)
	Snapshot(ctx context.Context) ([]domainoperation.Operation, error)
}

type Starter interface {
	Start(
		ctx context.Context,
		spec Spec,
	) (
		domainoperation.Operation,
		error,
	)
	Record(
		ctx context.Context,
		spec Spec,
		cause error,
	) (
		domainoperation.Operation,
		error,
	)
}

type Progressor interface {
	Progress(
		ctx context.Context,
		id string,
		item domainoperation.Item,
	) (
		domainoperation.Operation,
		error,
	)
}

type Settler interface {
	Finish(
		ctx context.Context,
		id string,
	) (
		domainoperation.Operation,
		error,
	)
	Fail(
		ctx context.Context,
		id string,
		cause error,
	) (
		domainoperation.Operation,
		error,
	)
	Cancel(
		ctx context.Context,
		id string,
	) (
		domainoperation.Operation,
		error,
	)
}

type Dismisser interface {
	Dismiss(
		ctx context.Context,
		id string,
	) (
		domainoperation.Operation,
		error,
	)
	DismissFailed(
		ctx context.Context,
		kind domainoperation.Kind,
		subject Subject,
	) error
}

type operations struct {
	rows  store.Operations
	clock Clock
}
