package apiclient

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiframe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apilink"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apistate"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcconn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const EventBuffer = 64

func Start(
	ctx context.Context,
	d *descriptor.Descriptor,
	stdio jsonrpcconn.Stdio,
	origin apiwire.Origin,
) (
	*Driver,
	error,
) {
	return New(ctx, d, apiwire.NewJSONRPCWire(jsonrpcconn.New(stdio)), nil, apiwire.Reconnect{}, origin)
}

func StartDial(
	ctx context.Context,
	d *descriptor.Descriptor,
	dial apiwire.Dial,
	policy apiwire.Reconnect,
	origin apiwire.Origin,
) (
	*Driver,
	error,
) {
	transport, err := dial(ctx)
	if err != nil {
		return nil, fmt.Errorf("apidriver: %s dial: %w", d.ID, err)
	}
	return New(ctx, d, apiwire.NewJSONRPCWire(jsonrpcconn.NewTransport(transport)), dial, policy, origin)
}

func New(
	ctx context.Context,
	d *descriptor.Descriptor,
	conn *apiwire.Wire,
	dial apiwire.Dial,
	policy apiwire.Reconnect,
	origin apiwire.Origin,
) (
	drv *Driver,
	err error,
) {
	if err = Handshake(ctx, d, conn); err != nil {
		return nil, errors.Join(err, conn.Close())
	}
	life, cancel := context.WithCancel(context.WithoutCancel(ctx))
	drv = assemble(d, conn, dial, policy, origin, cancel)
	go drv.dispatch.loop(life, conn)
	return drv, nil
}

func assemble(
	d *descriptor.Descriptor,
	conn *apiwire.Wire,
	dial apiwire.Dial,
	policy apiwire.Reconnect,
	origin apiwire.Origin,
	cancel context.CancelFunc,
) *Driver {
	out := make(chan apiframe.Event, EventBuffer)
	mem := apistate.NewMemory()
	turn := apistate.NewTurn()
	link := apilink.New(conn)
	steps := &stepper{spec: d, mem: mem, link: link}
	sess := &session{spec: d, mem: mem, turn: turn, steps: steps, origin: origin}
	redial := &redialer{spec: d, out: out, mem: mem, turn: turn, link: link, session: sess, dial: dial, policy: policy}
	return &Driver{
		spec:    d,
		out:     out,
		cancel:  cancel,
		link:    link,
		mem:     mem,
		session: sess,
		dispatch: &dispatcher{
			spec: d, out: out, mem: mem, turn: turn, link: link, session: sess, steps: steps, redial: redial,
		},
	}
}

func Handshake(
	ctx context.Context,
	d *descriptor.Descriptor,
	conn apiwire.Caller,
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
