package level

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const unsetLevel = "full-auto"

type Store struct {
	store port.Store[domain.AgentPermissionDefault, string]
}

func New(
	store port.Store[domain.AgentPermissionDefault, string],
) *Store {
	return &Store{store: store}
}

func (l *Store) Get(
	ctx context.Context,
) (
	level string,
	err error,
) {
	row, err := l.store.FindByKey(ctx, domain.DefaultPermissionLevelKey)
	if err != nil {
		return "", fmt.Errorf("agent: default permission level: %w", err)
	}
	if row == nil {
		return unsetLevel, nil
	}
	return row.Level, nil
}

func (l *Store) Set(
	ctx context.Context,
	level string,
) error {
	if !slices.Contains(domain.PermissionLevels(), level) {
		return fmt.Errorf("%w: unknown permission level %q", problem.ErrInvalidArgument, level)
	}
	row := domain.AgentPermissionDefault{ID: domain.DefaultPermissionLevelKey, Level: level}
	if err := l.store.Save(ctx, row); err != nil {
		return fmt.Errorf("agent: set default permission level: %w", err)
	}
	return nil
}
