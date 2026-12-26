package catalog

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
}
