package startup

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Reviving interface {
	Sweep(
		ctx context.Context,
	)

	Revive(
		ctx context.Context,
		blamed []extension.ID,
	) error

	Load(
		ctx context.Context,
	) error
}
