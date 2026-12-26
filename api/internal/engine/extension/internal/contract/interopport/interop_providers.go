package interopport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type InteropProviders interface {
	Serve(
		ctx context.Context,
		provider extension.ID,
		lane InteropLane,
		iface string,
		function string,
		args string,
		built model.Context,
		chain bound.ContextChain,
	) (
		result string,
		err error,
	)
}
