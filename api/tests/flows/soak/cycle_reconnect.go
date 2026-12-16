package soak

import "context"

func reconnectCycle(
	ctx context.Context,
	flow Flow,
) error {
	return wrapCycle("reconnect", flow.Reconnect(ctx))
}
