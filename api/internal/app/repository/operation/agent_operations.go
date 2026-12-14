package operation

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type AgentOperations struct {
	rows  store.Operations
	clock Clock
}

func NewAgentOperations(
	ctx context.Context,
	db *gorm.DB,
	clock Clock,
) (
	agent *AgentOperations,
	err error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, fmt.Errorf("repository/operation: agent operations: %w", err)
	}
	return &AgentOperations{rows: rows, clock: clock}, nil
}

func (a *AgentOperations) OpenCreates(
	ctx context.Context,
) (
	[]string,
	error,
) {
	return command.OpenCreates(ctx, a.rows)
}

func (a *AgentOperations) Fail(
	ctx context.Context,
	kind domainoperation.Kind,
	label string,
	thread domain.ThreadID,
	cause error,
) error {
	_, err := command.Record(ctx, a.rows, a.clock, Spec{
		Kind:    kind,
		Label:   label,
		Subject: Subject{Thread: thread},
	}, cause)
	return err
}

func (a *AgentOperations) Dismiss(
	ctx context.Context,
	kind domainoperation.Kind,
	thread domain.ThreadID,
) error {
	return command.DismissFailed(ctx, a.rows, a.clock, kind, Subject{Thread: thread})
}
