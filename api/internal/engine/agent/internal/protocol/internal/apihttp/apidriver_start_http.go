package apihttp

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/httpclient"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func StartApidriverHTTP(
	ctx context.Context,
	d *descriptor.Descriptor,
	client *httpclient.HTTPDriverClient,
	origin apiwire.ApidriverOrigin,
) (
	*apiclient.ApidriverDriver,
	error,
) {
	wire := newApidriverHTTPWire(client)
	return apiclient.NewApidriver(ctx, d, apiwire.NewApidriverWire(wire, wire, wire, wire), nil, apiwire.ApidriverReconnect{}, origin)
}
