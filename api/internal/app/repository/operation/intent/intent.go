package intent

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/intent"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
)

func New(
	ctx context.Context,
	db *gorm.DB,
	clock fact.Clock,
) (
	intents Keeper,
	err error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, fmt.Errorf("repository/operation: intents: %w", err)
	}
	return intent.NewIntentKeeper(rows, clock), nil
}
