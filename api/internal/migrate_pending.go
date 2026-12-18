package internal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/importer"
	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/core/home"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type migratePending struct {
	migrateFolders
	operations *importer.Importer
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
	return m.operations.Import(ctx, op)
}
