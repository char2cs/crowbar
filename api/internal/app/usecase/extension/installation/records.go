package installation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Records interface {
	List(
		ctx context.Context,
	) (
		[]*registry.Record,
		error,
	)

	Entry(
		id extension.ID,
	) (
		registry.Entry,
		bool,
	)
}
