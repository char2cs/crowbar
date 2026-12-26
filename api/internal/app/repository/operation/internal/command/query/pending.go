package query

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Pending struct {
	rows store.Operations
}

func NewPending(
	rows store.Operations,
) *Pending {
	return &Pending{rows: rows}
}

func (p *Pending) OpenOfThread(
	ctx context.Context,
	thread string,
) (
	[]domainoperation.Operation,
	error,
) {
	return p.rows.OpenOfThread(ctx, thread)
}
