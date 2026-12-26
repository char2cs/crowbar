package processgate

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"
)

type Scoper interface {
	Scope(
		ctx context.Context,
		call model.Context,
	) (
		scope tree.Scope,
		err error,
	)
}
