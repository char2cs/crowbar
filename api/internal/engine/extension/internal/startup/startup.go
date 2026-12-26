package startup

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Startup interface {
	Sweep(
		ctx context.Context,
	)

	SeedBundled(
		ctx context.Context,
	) error

	Revive(
		ctx context.Context,
		blamed []extension.ID,
	) error

	Load(
		ctx context.Context,
	) error
}
