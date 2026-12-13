package operation

import (
	"context"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Importer struct {
	rows store.Operations
}

func NewImporter(
	ctx context.Context,
	db *gorm.DB,
) (
	*Importer,
	error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, err
	}
	return &Importer{rows: rows}, nil
}

func (i *Importer) Import(
	ctx context.Context,
	imported domainoperation.Operation,
) error {
	return command.Import(ctx, i.rows, imported)
}
