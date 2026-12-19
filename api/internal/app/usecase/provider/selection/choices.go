package selection

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
)

type Choices interface {
	Choices(
		ctx context.Context,
	) (
		providers []agent.Provider,
		err error,
	)
	SetChoices(
		ctx context.Context,
		prefs []agent.ProviderPreference,
	) error
}
