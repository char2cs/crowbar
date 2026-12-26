package offer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
)

type Source interface {
	Providers(
		ctx context.Context,
	) (
		[]agent.Provider,
		error,
	)
}
