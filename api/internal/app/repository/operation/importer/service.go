package importer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/start"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type importService struct {
	rows store.Operations
}

func (i *importService) Import(
	ctx context.Context,
	imported domainoperation.Operation,
) error {
	return start.Import(ctx, i.rows, imported)
}
