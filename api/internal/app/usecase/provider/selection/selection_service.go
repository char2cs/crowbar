package selection

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
)

type selectionService struct {
	choices Choices
	levels  Levels
}

func (s *selectionService) ReplaceChoices(
	ctx context.Context,
	prefs []agent.ProviderPreference,
) (
	providers []agent.Provider,
	err error,
) {
	if err = checkPreferences(prefs); err != nil {
		return nil, err
	}
	if err = s.choices.SetChoices(ctx, prefs); err != nil {
		return nil, fmt.Errorf("provider: replace choices: %w", err)
	}
	return s.currentChoices(ctx)
}

func (s *selectionService) DefaultPermissionLevel(
	ctx context.Context,
) (
	level string,
	err error,
) {
	level, err = s.levels.DefaultPermissionLevel(ctx)
	if err != nil {
		return "", fmt.Errorf("provider: default permission level: %w", err)
	}
	return level, nil
}

func (s *selectionService) SetDefaultPermissionLevel(
	ctx context.Context,
	level string,
) error {
	if err := s.levels.SetDefaultPermissionLevel(ctx, level); err != nil {
		return fmt.Errorf("provider: set default permission level: %w", err)
	}
	return nil
}

func (s *selectionService) currentChoices(
	ctx context.Context,
) (
	providers []agent.Provider,
	err error,
) {
	providers, err = s.choices.Choices(ctx)
	if err != nil {
		return nil, fmt.Errorf("provider: choices: %w", err)
	}
	return providers, nil
}

func New(
	choices Choices,
	levels Levels,
) Selection {
	return &selectionService{choices: choices, levels: levels}
}
