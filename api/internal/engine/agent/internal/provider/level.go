package provider

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const unsetLevel = "full-auto"

type Level struct {
	store port.Store[domain.AgentPermissionDefault, string]
}

func NewLevel(
	store port.Store[domain.AgentPermissionDefault, string],
) *Level {
	return &Level{store: store}
}

func (l *Level) Get(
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

func (l *Level) Set(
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
