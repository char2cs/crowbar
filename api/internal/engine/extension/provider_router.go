package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

type providerRouter struct {
	extension *Extension
}

func (r providerRouter) Serve(
	ctx context.Context,
	provider domain.ExtensionID,
	lane interopport.Lane,
	iface string,
	function string,
	args string,
	built model.Context,
	chain scope.Chain,
) (
	result string,
	err error,
) {
	exports, err := r.extension.exports(ctx, provider, serveRoute(poolLane(lane)), r.extension.standard)
	if err != nil {
		return "", err
	}
	return exports.Serve(bound.BindChain(ctx, chain), iface, function, args, built)
}

func poolLane(
	lane interopport.Lane,
) (
	mapped pool.Lane,
) {
	if lane == interopport.BackgroundLane {
		return pool.Background
	}
	return pool.User
}
