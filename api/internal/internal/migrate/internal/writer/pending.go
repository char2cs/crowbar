package writer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/home"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Pending struct {
	Folders
	ImportOperation func(context.Context, domainoperation.Operation) error
}

func (m Pending) Open(
	context.Context,
	home.Home,
) (
	migration.PendingSession,
	error,
) {
	return m, nil
}

func (m Pending) PutOperation(
	ctx context.Context,
	op domainoperation.Operation,
) error {
	return m.ImportOperation(ctx, op)
}
