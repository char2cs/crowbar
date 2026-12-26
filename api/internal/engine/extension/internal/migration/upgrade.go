package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Upgrade interface {
	Run(
		ctx context.Context,
		offer registry.Offer,
		storage int,
	) error
}
