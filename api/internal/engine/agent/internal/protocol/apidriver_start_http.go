package protocol

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func StartApidriverHTTP(
	ctx context.Context,
	d *descriptor.Descriptor,
	client *HTTPDriverClient,
	origin ApidriverOrigin,
) (
	*ApidriverDriver,
	error,
) {
	wire := newApidriverHTTPWire(client)
	return newApidriver(ctx, d, newApidriverWire(wire, wire, wire, wire), nil, ApidriverReconnect{}, origin)
}
