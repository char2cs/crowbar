package protocol

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

const apidriverEventBuffer = 64

func StartApidriver(
	ctx context.Context,
	d *descriptor.Descriptor,
	stdio JSONRPCStdio,
	origin ApidriverOrigin,
) (
	*ApidriverDriver,
	error,
) {
	return newApidriver(ctx, d, newApidriverJSONRPCWire(NewJSONRPC(stdio)), nil, ApidriverReconnect{}, origin)
}

func StartApidriverDial(
	ctx context.Context,
	d *descriptor.Descriptor,
	dial ApidriverDial,
	policy ApidriverReconnect,
	origin ApidriverOrigin,
) (
	*ApidriverDriver,
	error,
) {
	transport, err := dial(ctx)
	if err != nil {
		return nil, fmt.Errorf("apidriver: %s dial: %w", d.ID, err)
	}
	return newApidriver(ctx, d, newApidriverJSONRPCWire(NewJSONRPCTransport(transport)), dial, policy, origin)
}

func newApidriver(
	ctx context.Context,
	d *descriptor.Descriptor,
	conn *apidriverWire,
	dial ApidriverDial,
	policy ApidriverReconnect,
	origin ApidriverOrigin,
) (
	drv *ApidriverDriver,
	err error,
) {
	if err = apidriverHandshake(ctx, d, conn); err != nil {
		return nil, errors.Join(err, conn.Close())
	}
	life, cancel := context.WithCancel(context.WithoutCancel(ctx))
	drv = &ApidriverDriver{
		spec:        d,
		out:         make(chan ApidriverEvent, apidriverEventBuffer),
		origin:      origin,
		dial:        dial,
		policy:      policy,
		cancel:      cancel,
		conn:        conn,
		remembered:  map[string]string{},
		literals:    mapping.OutboundLiterals{},
		frameValues: map[string]apidriverFrameValue{},
	}
	go drv.translateLoop(life, conn)
	return drv, nil
}

func apidriverHandshake(
	ctx context.Context,
	d *descriptor.Descriptor,
	conn apidriverCaller,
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
