package interopport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type Providers interface {
	Serve(
		ctx context.Context,
		provider domain.ExtensionID,
		lane Lane,
		iface string,
		function string,
		args string,
		built model.Context,
		chain scope.Chain,
	) (
		result string,
		err error,
	)
}
