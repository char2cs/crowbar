package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

type providerRouter struct {
	extension *Extension
}

func (r providerRouter) Serve(
	ctx context.Context,
	provider domain.ExtensionID,
	lane contract.InteropLane,
	iface string,
	function string,
	args string,
	built model.Context,
	chain contract.ContextChain,
) (
	result string,
	err error,
) {
	exports, err := r.extension.exports(ctx, provider, host.ServeRoute(poolLane(lane)), r.extension.standard)
	if err != nil {
		return "", err
	}
	return exports.Serve(contract.BindChain(ctx, chain), iface, function, args, built)
}

func poolLane(
	lane contract.InteropLane,
) (
	mapped pool.Lane,
) {
	if lane == contract.InteropBackgroundLane {
		return pool.Background
	}
	return pool.User
}
