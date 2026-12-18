package importer

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Importer interface {
	Import(
		ctx context.Context,
		imported space.Space,
	) error
}

func New(
	db *gorm.DB,
) (
	Importer,
	error,
) {
	rows, err := store.New(db)
	if err != nil {
		return nil, fmt.Errorf("space importer: %w", err)
	}
	return &importService{commands: command.New(rows)}, nil
}
