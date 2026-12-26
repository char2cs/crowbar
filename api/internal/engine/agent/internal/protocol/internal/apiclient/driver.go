package apiclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apidriver"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/connectref"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/jsonrpcconn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/turnstate"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiframe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/apistate"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type driver struct {
	spec     *descriptor.Descriptor
	out      chan apiframe.Event
	cancel   context.CancelFunc
	link     *link
	mem      apistate.Memory
	session  *session
	dispatch *dispatcher
}

func (drv *driver) Events() <-chan apiframe.Event { return drv.out }

func (drv *driver) Reply(
	askID json.RawMessage,
	rendered []byte,
) error {
	return drv.link.Current().Reply(askID, json.RawMessage(rendered))
}

func (drv *driver) Send(
	ctx context.Context,
	canonical string,
	values map[string]string,
) error {
	merged, literals := drv.mem.Outbound(values)
	wireEvent, params, ok := mapping.NewOutbound(drv.spec).Typed(canonical, merged, literals)
	if !ok {
		return fmt.Errorf("apidriver: %s does not declare outbound event %q", drv.spec.ID, canonical)
	}
	if _, err := drv.link.Current().Call(ctx, wireEvent, params); err != nil {
		return fmt.Errorf("apidriver: %s: %s: %w", drv.spec.ID, wireEvent, err)
	}
	return nil
}

func (drv *driver) EstablishSession(
	ctx context.Context,
	canonical string,
	values map[string]string,
) (
	map[string]string,
	error,
) {
	return drv.session.establish(ctx, canonical, values)
}

func (drv *driver) Dispatch(
	ctx context.Context,
	canonical string,
	values map[string]string,
) (
	map[string]string,
	error,
) {
	return drv.dispatch.dispatch(ctx, canonical, values)
}

func (drv *driver) InjectAt(
	ctx context.Context,
	at string,
	values map[string]string,
) error {
	return drv.dispatch.injectAt(ctx, at, values)
}

func (drv *driver) Overflowed() bool { return drv.link.Current().Overflowed() }

func (drv *driver) Close() error {
	drv.cancel()
	return drv.link.Current().Close()
}

func emit(
	ctx context.Context,
	out chan<- apiframe.Event,
	event apiframe.Event,
) bool {
	select {
	case out <- event:
		return true
	case <-ctx.Done():
		return false
	}
}

const EventBuffer = 64

func Start(
	ctx context.Context,
	d *descriptor.Descriptor,
	stdio connectref.Stdio,
	origin apiwire.Origin,
) (
	apidriver.Conn,
	error,
) {
	return New(ctx, d, jsonrpcconn.New(stdio), nil, apiwire.Reconnect{}, origin)
}

func StartDial(
	ctx context.Context,
	d *descriptor.Descriptor,
	dial apiwire.Dial,
	policy apiwire.Reconnect,
	origin apiwire.Origin,
) (
	apidriver.Conn,
	error,
) {
	transport, err := dial(ctx)
	if err != nil {
		return apidriver.Conn{}, fmt.Errorf("apidriver: %s dial: %w", d.ID, err)
	}
	return New(ctx, d, jsonrpcconn.NewTransport(transport), dial, policy, origin)
}

func New(
	ctx context.Context,
	d *descriptor.Descriptor,
	wire *apiwire.Wire,
	dial apiwire.Dial,
	policy apiwire.Reconnect,
	origin apiwire.Origin,
) (
	conn apidriver.Conn,
	err error,
) {
	if err = Handshake(ctx, d, wire); err != nil {
		return apidriver.Conn{}, errors.Join(err, wire.Close())
	}
	life, cancel := context.WithCancel(context.WithoutCancel(ctx))
	drv := assemble(d, wire, dial, policy, origin, cancel)
	go drv.dispatch.loop(life, wire)
	return apidriver.Conn{Frames: drv, Session: drv, Control: drv}, nil
}

func assemble(
	d *descriptor.Descriptor,
	conn *apiwire.Wire,
	dial apiwire.Dial,
	policy apiwire.Reconnect,
	origin apiwire.Origin,
	cancel context.CancelFunc,
) *driver {
	out := make(chan apiframe.Event, EventBuffer)
	mem := apistate.NewMemory()
	turn := turnstate.New()
	held := newLink(conn)
	steps := &stepper{spec: d, mem: mem, link: held}
	sess := &session{spec: d, mem: mem, turn: turn, steps: steps, origin: origin}
	redial := &redialer{spec: d, out: out, mem: mem, turn: turn, link: held, session: sess, dial: dial, policy: policy}
	return &driver{
		spec:    d,
		out:     out,
		cancel:  cancel,
		link:    held,
		mem:     mem,
		session: sess,
		dispatch: &dispatcher{
			spec: d, out: out, mem: mem, turn: turn, link: held, session: sess, steps: steps, redial: redial,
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

func CallOnce(
	ctx context.Context,
	d *descriptor.Descriptor,
	dial apiwire.Dial,
	method string,
	params map[string]any,
) (
	json.RawMessage,
	error,
) {
	transport, err := dial(ctx)
	if err != nil {
		return nil, fmt.Errorf("apidriver: %s dial: %w", d.ID, err)
	}
	conn := jsonrpcconn.NewTransport(transport)
	defer func() {
		if err := conn.Close(); err != nil {
			slog.WarnContext(ctx, "apidriver: close one-off call", "provider", d.ID, "err", err)
		}
	}()
	if err := Handshake(ctx, d, conn); err != nil {
		return nil, err
	}
	raw, err := conn.Call(ctx, method, params)
	if err != nil {
		return nil, fmt.Errorf("apidriver: %s: %s: %w", d.ID, method, err)
	}
	return raw, nil
}
