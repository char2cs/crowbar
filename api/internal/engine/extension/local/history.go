package local

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type History interface {
	Changes(
		ctx context.Context,
	) (
		changes <-chan struct{},
	)
	Records(
		ctx context.Context,
	) (
		records []registry.Record,
		err error,
	)
}
