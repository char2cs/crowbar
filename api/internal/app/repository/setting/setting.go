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
	values *Values,
	extension *ExtensionSettings,
	err error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, nil, err
	}
	return &Values{rows: rows}, &ExtensionSettings{rows: rows}, nil
}
