package level

import (
	"context"
	"fmt"
	"slices"

	domainpermission "github.com/char2cs/crowbar/api/internal/domain/permission"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const unsetLevel = "full-auto"

type persisted struct {
	store port.Store[domainpermission.PermissionDefault, string]
}

func New(
	store port.Store[domainpermission.PermissionDefault, string],
) Store {
	return &persisted{store: store}
}

func (l *persisted) Get(
	ctx context.Context,
) (
	level string,
	err error,
) {
	row, err := l.store.FindByKey(ctx, domainpermission.PermissionDefaultLevelKey)
	if err != nil {
		return "", fmt.Errorf("agent: default permission level: %w", err)
	}
	if row == nil {
		return unsetLevel, nil
	}
	return row.Level, nil
}

func (l *persisted) Set(
	ctx context.Context,
	level string,
) error {
	if !slices.Contains(domainpermission.PermissionLevels(), level) {
		return fmt.Errorf("%w: unknown permission level %q", problem.ErrInvalidArgument, level)
	}
	row := domainpermission.PermissionDefault{ID: domainpermission.PermissionDefaultLevelKey, Level: level}
	if err := l.store.Save(ctx, row); err != nil {
		return fmt.Errorf("agent: set default permission level: %w", err)
	}
	return nil
}
