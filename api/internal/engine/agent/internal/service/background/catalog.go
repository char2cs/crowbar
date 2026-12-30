package background

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
)

type Catalog interface {
	Providers(
		ctx context.Context,
	) (
		[]agent.Provider,
		error,
	)
}
