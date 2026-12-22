package data

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite/gormstore"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/store"
)

func OpenRows[T any](
	db *gorm.DB,
) (
	rows store.ScopedStore[T, string],
	err error,
) {
	rows, err = gormstore.NewFromDB[T, string](db)
	if err != nil {
		return nil, fmt.Errorf("rows: %w", err)
	}
	return rows, nil
}
