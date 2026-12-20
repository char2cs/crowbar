package internal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/home"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type migratePending struct {
	migrateFolders
	importOperation func(context.Context, domainoperation.Operation) error
}

func (m migratePending) Open(
	context.Context,
	home.Home,
) (
	migration.PendingSession,
	error,
) {
	return m, nil
}

func (m migratePending) PutOperation(
	ctx context.Context,
	op domainoperation.Operation,
) error {
	return m.importOperation(ctx, op)
}
