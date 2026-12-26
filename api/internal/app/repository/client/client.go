package client

import (
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/client/internal/store"
)

func New(
	db *gorm.DB,
) (
	reader Reader,
	writer Writer,
	err error,
) {
	rows, err := store.New(db)
	if err != nil {
		return nil, nil, err
	}
	repo := clients{rows: rows}
	return repo, repo, nil
}
