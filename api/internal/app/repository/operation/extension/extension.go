package extension

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"gorm.io/gorm"
)

func New(
	ctx context.Context,
	db *gorm.DB,
	clock fact.Clock,
) (
	extension Operations,
	err error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, fmt.Errorf("repository/operation: extension operations: %w", err)
	}
	return &extensionService{rows: rows, clock: clock}, nil
}
