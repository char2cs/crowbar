package provider

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
)

type Catalog interface {
	List(
		ctx context.Context,
	) (
		providers []agent.Provider,
		err error,
	)
	Models(
		providerID string,
	) []string
	Choices(
		ctx context.Context,
	) (
		providers []agent.Provider,
		err error,
	)
}
