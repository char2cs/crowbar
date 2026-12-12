package operation

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
)

type AgentOperations struct {
	rows store.Operations
}

func NewAgentOperations(
	ctx context.Context,
	db *gorm.DB,
) (
	agent *AgentOperations,
	err error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, fmt.Errorf("repository/operation: agent operations: %w", err)
	}
	return &AgentOperations{rows: rows}, nil
}

func (a *AgentOperations) OpenCreates(
	ctx context.Context,
) (
	[]string,
	error,
) {
	return command.OpenCreates(ctx, a.rows)
}
