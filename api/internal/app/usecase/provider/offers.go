package provider

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Offers interface {
	List(
		ctx context.Context,
	) (
		providers []domain.AgentProvider,
		err error,
	)
	Models(
		providerID string,
	) []string
}
