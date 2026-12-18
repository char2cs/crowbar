package catalog

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Catalog interface {
	List(
		ctx context.Context,
	) (
		providers []domain.AgentProvider,
		err error,
	)
	Models(
		providerID string,
	) []string
	Choices(
		ctx context.Context,
	) (
		providers []domain.AgentProvider,
		err error,
	)
}

func New(
	offers Offers,
	choices CatalogChoices,
) Catalog {
	return &catalogService{offers: offers, choices: choices}
}
