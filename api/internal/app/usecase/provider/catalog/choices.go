package catalog

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type CatalogChoices interface {
	Choices(
		ctx context.Context,
	) (
		providers []domain.AgentProvider,
		err error,
	)
}
