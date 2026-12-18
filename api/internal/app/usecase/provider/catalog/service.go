package catalog

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type catalogService struct {
	offers  Offers
	choices CatalogChoices
}

func (s *catalogService) List(
	ctx context.Context,
) (
	providers []domain.AgentProvider,
	err error,
) {
	providers, err = s.offers.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("provider: list: %w", err)
	}
	return providers, nil
}

func (s *catalogService) Models(
	providerID string,
) []string {
	return s.offers.Models(providerID)
}

func (s *catalogService) Choices(
	ctx context.Context,
) (
	providers []domain.AgentProvider,
	err error,
) {
	providers, err = s.choices.Choices(ctx)
	if err != nil {
		return nil, fmt.Errorf("provider: choices: %w", err)
	}
	return providers, nil
}
