package apiclient

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiframe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcconn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

const ApidriverEventBuffer = 64

func StartApidriver(
	ctx context.Context,
	d *descriptor.Descriptor,
	stdio jsonrpcconn.JSONRPCStdio,
	origin apiwire.ApidriverOrigin,
) (
	*ApidriverDriver,
	error,
) {
	return NewApidriver(ctx, d, apiwire.NewApidriverJSONRPCWire(jsonrpcconn.NewJSONRPC(stdio)), nil, apiwire.ApidriverReconnect{}, origin)
}

func StartApidriverDial(
	ctx context.Context,
	d *descriptor.Descriptor,
	dial apiwire.ApidriverDial,
	policy apiwire.ApidriverReconnect,
	origin apiwire.ApidriverOrigin,
) (
	*ApidriverDriver,
	error,
) {
	transport, err := dial(ctx)
	if err != nil {
		return nil, fmt.Errorf("apidriver: %s dial: %w", d.ID, err)
	}
	return NewApidriver(ctx, d, apiwire.NewApidriverJSONRPCWire(jsonrpcconn.NewJSONRPCTransport(transport)), dial, policy, origin)
}

func NewApidriver(
	ctx context.Context,
	d *descriptor.Descriptor,
	conn *apiwire.ApidriverWire,
	dial apiwire.ApidriverDial,
	policy apiwire.ApidriverReconnect,
	origin apiwire.ApidriverOrigin,
) (
	drv *ApidriverDriver,
	err error,
) {
	if err = ApidriverHandshake(ctx, d, conn); err != nil {
		return nil, errors.Join(err, conn.Close())
	}
	life, cancel := context.WithCancel(context.WithoutCancel(ctx))
	drv = &ApidriverDriver{
		spec:        d,
		out:         make(chan apiframe.ApidriverEvent, ApidriverEventBuffer),
		origin:      origin,
		dial:        dial,
		policy:      policy,
		cancel:      cancel,
		conn:        conn,
		remembered:  map[string]string{},
		literals:    mapping.OutboundLiterals{},
		frameValues: map[string]apiframe.ApidriverFrameValue{},
	}
	go drv.translateLoop(life, conn)
	return drv, nil
}

func ApidriverHandshake(
	ctx context.Context,
	d *descriptor.Descriptor,
	conn apiwire.ApidriverCaller,
) error {
	if d.Runtime.API.Delivery == descriptor.APIDeliveryHTTP {
		return nil
	}
	handshake := d.Runtime.API.Handshake
	if handshake.Call == "" {
		return fmt.Errorf("apidriver: descriptor %s declares no handshake call", d.ID)
	}
	params := handshake.Params
	if params == nil {
		params = map[string]any{}
	}
	if _, err := conn.Call(ctx, handshake.Call, params); err != nil {
		return fmt.Errorf("apidriver: %s handshake: %w", d.ID, err)
	}
	if handshake.Notify == "" {
		return nil
	}
	if err := conn.Notify(handshake.Notify, map[string]any{}); err != nil {
		return fmt.Errorf("apidriver: %s %s: %w", d.ID, handshake.Notify, err)
	}
	return nil
}
