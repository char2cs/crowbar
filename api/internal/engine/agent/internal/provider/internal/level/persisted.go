package level

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/record"
)

const unsetLevel = "full-auto"

type persisted struct {
	store record.Store[setting.PermissionDefault, string]
}

func New(
	store record.Store[setting.PermissionDefault, string],
) Store {
	return &persisted{store: store}
}

func (l *persisted) Get(
	ctx context.Context,
) (
	level string,
	err error,
) {
	row, err := l.store.FindByKey(ctx, setting.PermissionDefaultLevelKey)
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
	if !slices.Contains(setting.PermissionLevels(), level) {
		return fmt.Errorf("%w: unknown permission level %q", problem.ErrInvalidArgument, level)
	}
	row := setting.PermissionDefault{ID: setting.PermissionDefaultLevelKey, Level: level}
	if err := l.store.Save(ctx, row); err != nil {
		return fmt.Errorf("agent: set default permission level: %w", err)
	}
	return nil
}
