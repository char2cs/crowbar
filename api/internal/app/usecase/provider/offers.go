package provider

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
)

type Offers interface {
	List(
		ctx context.Context,
	) (
		providers []agent.Provider,
		err error,
	)
	Models(
		providerID string,
	) []string
}
