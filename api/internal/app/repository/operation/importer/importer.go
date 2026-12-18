package importer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"gorm.io/gorm"
)

func New(
	ctx context.Context,
	db *gorm.DB,
) (
	Importer,
	error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, err
	}
	return &importService{rows: rows}, nil
}

type Importer interface {
	Import(
		ctx context.Context,
		imported domainoperation.Operation,
	) error
}
