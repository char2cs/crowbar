package migration

import (
	"context"

	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

type LegacyOperations struct {
	rows []legacyOperation
}

func ReadLegacyOperations(
	ctx context.Context,
	view *gormdb.DB,
) (
	operations LegacyOperations,
	err error,
) {
	rows, err := readRows[legacyOperation](ctx, view, legacyOperation{}.TableName(), "operations")
	if err != nil {
		return LegacyOperations{}, err
	}
	return LegacyOperations{rows: rows}, nil
}

func (o LegacyOperations) Operations(
	context.Context,
	home.Home,
) (
	[]legacyOperation,
	error,
) {
	return o.rows, nil
}
