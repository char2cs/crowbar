package setting

import (
	"context"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/setting/internal/store"
)

func New(
	ctx context.Context,
	db *gorm.DB,
) (
	reader Reader,
	writer Writer,
	err error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, nil, err
	}
	repo := settings{rows: rows}
	return repo, repo, nil
}
