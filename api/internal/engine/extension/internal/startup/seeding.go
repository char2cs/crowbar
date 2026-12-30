package startup

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Seeding interface {
	SeedBundled(
		ctx context.Context,
	) error

	Contain(
		ctx context.Context,
		held *registry.Record,
		failure error,
	) error
}
