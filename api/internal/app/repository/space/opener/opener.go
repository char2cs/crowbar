package opener

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/store"
)

type Opener interface {
	Open(
		ctx context.Context,
	) (
		ids []string,
		err error,
	)
}

func New(
	db *gorm.DB,
) (
	Opener,
	error,
) {
	rows, err := store.New(db)
	if err != nil {
		return nil, fmt.Errorf("space repository: opener: %w", err)
	}
	return &openService{store: rows}, nil
}
