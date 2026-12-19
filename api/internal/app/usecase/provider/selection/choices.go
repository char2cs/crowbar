package selection

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Choices interface {
	Choices(
		ctx context.Context,
	) (
		providers []domain.AgentProvider,
		err error,
	)
	SetChoices(
		ctx context.Context,
		prefs []domain.AgentProviderPreference,
	) error
}
