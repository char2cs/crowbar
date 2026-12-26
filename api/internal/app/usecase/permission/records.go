package permission

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Records interface {
	List(
		ctx context.Context,
	) (
		[]*registry.Record,
		error,
	)
}
