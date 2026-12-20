package catalog

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
)

type catalogService struct {
	offers  Offers
	choices Choices
}

func (s *catalogService) List(
	ctx context.Context,
) (
	providers []agent.Provider,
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
	offers Offers,
	choices Choices,
) Catalog {
	return &catalogService{offers: offers, choices: choices}
}
