package processgate

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Requirer interface {
	Require(
		ctx context.Context,
		capabilities ...registry.Capability,
	) (
		call model.Context,
		err error,
	)
}
