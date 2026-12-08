package provider

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Catalog interface {
	Providers(
		ctx context.Context,
	) (
		[]domain.AgentProvider,
		error,
	)
}
