package operation

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
)

type Intent = command.Intent

func NewIntents(
	ctx context.Context,
	db *gorm.DB,
	clock Clock,
) (
	intents *command.IntentKeeper,
	err error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, fmt.Errorf("repository/operation: intents: %w", err)
	}
	return command.NewIntentKeeper(rows, clock), nil
}
