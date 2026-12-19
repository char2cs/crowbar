package selection

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Selection interface {
	ReplaceChoices(
		ctx context.Context,
		prefs []domain.AgentProviderPreference,
	) (
		providers []domain.AgentProvider,
		err error,
	)
	DefaultPermissionLevel(
		ctx context.Context,
	) (
		level string,
		err error,
	)
	SetDefaultPermissionLevel(
		ctx context.Context,
		level string,
	) error
}

func New(
	choices Choices,
	levels Levels,
) Selection {
	return &selectionService{choices: choices, levels: levels}
}
