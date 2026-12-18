package agent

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
	agent Operations,
	err error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, fmt.Errorf("repository/operation: agent operations: %w", err)
	}
	return &agentService{rows: rows, clock: clock}, nil
}
