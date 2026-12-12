package internal

import (
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/store"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

func openRows[T any](
	db *gorm.DB,
) (
	rows store.ScopedStore[T, string],
	err error,
) {
	rows, err = storesqlite.NewFromDB[T, string](db)
	if err != nil {
		return nil, fmt.Errorf("rows: %w", err)
	}
	return rows, nil
}
