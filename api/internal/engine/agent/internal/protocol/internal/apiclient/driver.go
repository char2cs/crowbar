package apiclient

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiframe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apilink"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apistate"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type Driver struct {
	spec     *descriptor.Descriptor
	out      chan apiframe.Event
	cancel   context.CancelFunc
	link     *apilink.Link
	mem      *apistate.Memory
	session  *session
	dispatch *dispatcher
}

func (drv *Driver) Events() <-chan apiframe.Event { return drv.out }

func (drv *Driver) Reply(
	askID json.RawMessage,
	rendered []byte,
) error {
	return drv.link.Current().Reply(askID, json.RawMessage(rendered))
}

func (drv *Driver) Send(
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

func (drv *Driver) EstablishSession(
	ctx context.Context,
	canonical string,
	values map[string]string,
) (
	map[string]string,
	error,
) {
	return drv.session.establish(ctx, canonical, values)
}

func (drv *Driver) Dispatch(
	ctx context.Context,
	canonical string,
	values map[string]string,
) (
	map[string]string,
	error,
) {
	return drv.dispatch.dispatch(ctx, canonical, values)
}

func (drv *Driver) InjectAt(
	ctx context.Context,
	at string,
	values map[string]string,
) error {
	return drv.dispatch.injectAt(ctx, at, values)
}

func (drv *Driver) Overflowed() bool { return drv.link.Current().Overflowed() }

func (drv *Driver) Close() error {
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
