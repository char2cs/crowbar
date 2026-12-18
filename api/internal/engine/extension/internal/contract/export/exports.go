package export

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/wire"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const unexpectedResult = "guest returned an unexpected result"

type Exports interface {
	Action(
		ctx context.Context,
		id string,
		built model.Context,
		values string,
	) (
		result runtime.ActionResult,
		err error,
	)
	Prepare(
		ctx context.Context,
		id string,
		built model.Context,
		values string,
	) (
		result runtime.ActionResult,
		err error,
	)
	OnEvent(
		ctx context.Context,
		id string,
		name string,
		payload string,
		built model.Context,
	) (
		err error,
	)
	Activate(
		ctx context.Context,
		built model.Context,
	) (
		err error,
	)
	Deactivate(
		ctx context.Context,
	) (
		err error,
	)
	Serve(
		ctx context.Context,
		iface string,
		function string,
		args string,
		built model.Context,
	) (
		result string,
		err error,
	)
	Slot(
		ctx context.Context,
		surface string,
		builts []model.Context,
	) (
		items [][]runtime.SlotItem,
		err error,
	)
	McpCall(
		ctx context.Context,
		name string,
		args string,
		built model.Context,
	) (
		outcome runtime.ToolOutcome,
		err error,
	)
}
type exports struct {
	states   States
	instance runtime.Instance
	clock    scope.Clock
}

func New(
	instance runtime.Instance,
	states States,
	clock scope.Clock,
) Exports {
	return &exports{states: states, instance: instance, clock: clock}
}

func (e *exports) enter(
	ctx context.Context,
	built model.Context,
) (
	entered context.Context,
	cancel context.CancelFunc,
	wired runtime.Context,
	err error,
) {
	return e.enterWith(ctx, built, e.states.CallState(built))
}

func (e *exports) enterWith(
	ctx context.Context,
	built model.Context,
	state callstate.State,
) (
	entered context.Context,
	cancel context.CancelFunc,
	wired runtime.Context,
	err error,
) {
	wired, err = wire.Context(built)
	if err != nil {
		return ctx, func() {}, wired, err
	}
	bounded, cancel := bound.Within(ctx, built)
	return callstate.WithState(bound.Bind(bounded, built), state), cancel, wired, nil
}

func first[T any](
	results []any,
) (
	value T,
	err error,
) {
	if len(results) != 1 {
		return value, fault.Failed{Reason: unexpectedResult}
	}
	value, isExpected := results[0].(T)
	if !isExpected {
		return value, fault.Failed{Reason: unexpectedResult}
	}
	return value, nil
}

func settled[O any](
	results []any,
	callErr error,
) (
	ok O,
	err error,
) {
	if callErr != nil {
		return ok, callErr
	}
	result, err := first[runtime.Result[O, runtime.Error]](results)
	if err != nil {
		return ok, err
	}
	if result.Failed {
		return ok, wireFailure(result.Err)
	}
	return result.Ok, nil
}

func SettledText(
	results []any,
	callErr error,
) (
	err error,
) {
	if callErr != nil {
		return callErr
	}
	result, err := first[runtime.Result[runtime.Unit, string]](results)
	if err != nil {
		return err
	}
	if result.Failed {
		return fault.Failed{Reason: result.Err}
	}
	return nil
}

const exportAction = "action"

func (e *exports) Action(
	ctx context.Context,
	id string,
	built model.Context,
	values string,
) (
	result runtime.ActionResult,
	err error,
) {
	return e.act(ctx, id, built, values, e.states.CallState(built))
}

func (e *exports) Prepare(
	ctx context.Context,
	id string,
	built model.Context,
	values string,
) (
	result runtime.ActionResult,
	err error,
) {
	return e.act(ctx, id, built, values, e.states.PrepareState(built))
}

func (e *exports) act(
	ctx context.Context,
	id string,
	built model.Context,
	values string,
	state callstate.State,
) (
	result runtime.ActionResult,
	err error,
) {
	entered, cancel, wired, err := e.enterWith(ctx, built, state)
	if err != nil {
		return result, err
	}
	defer cancel()
	return settled[runtime.ActionResult](e.instance.Call(entered, exportAction, id, wired, values))
}

const exportOnEvent = "on-event"

func (e *exports) OnEvent(
	ctx context.Context,
	id string,
	name string,
	payload string,
	built model.Context,
) (
	err error,
) {
	entered, cancel, wired, err := e.enter(ctx, built)
	if err != nil {
		return err
	}
	defer cancel()
	_, err = settled[runtime.Unit](e.instance.Call(entered, exportOnEvent, id, name, payload, wired))
	return err
}

const (
	exportActivate   = "activate"
	exportDeactivate = "deactivate"
)

func (e *exports) Activate(
	ctx context.Context,
	built model.Context,
) (
	err error,
) {
	entered, cancel, wired, err := e.enter(ctx, built)
	if err != nil {
		return err
	}
	defer cancel()
	return SettledText(e.instance.Call(entered, exportActivate, wired))
}

func (e *exports) Deactivate(
	ctx context.Context,
) (
	err error,
) {
	bounded, cancel := context.WithDeadline(ctx, e.clock.Now().Add(ceiling.CallWallClock))
	defer cancel()
	_, err = e.instance.Call(bounded, exportDeactivate)
	return err
}

const exportServe = "serve"

func (e *exports) Serve(
	ctx context.Context,
	iface string,
	function string,
	args string,
	built model.Context,
) (
	result string,
	err error,
) {
	entered, cancel, wired, err := e.enter(ctx, built)
	if err != nil {
		return result, err
	}
	defer cancel()
	return settled[string](e.instance.Call(entered, exportServe, iface, function, args, wired))
}

const (
	exportSlot       = "slot"
	slotNeedsContext = "slot needs at least one context"
)

func (e *exports) Slot(
	ctx context.Context,
	surface string,
	builts []model.Context,
) (
	items [][]runtime.SlotItem,
	err error,
) {
	if len(builts) == 0 {
		return nil, fault.Invalid{Reason: slotNeedsContext}
	}
	wired := make([]runtime.Context, 0, len(builts))
	for _, built := range builts {
		one, wireErr := wire.Context(built)
		if wireErr != nil {
			return nil, wireErr
		}
		wired = append(wired, one)
	}
	bounded, cancel := bound.Within(ctx, builts[0])
	defer cancel()
	results, err := e.instance.Call(bound.Bind(bounded, builts[0]), exportSlot, surface, wired)
	if err != nil {
		return nil, err
	}
	return first[[][]runtime.SlotItem](results)
}

const exportMcpCall = "mcp-call"

func (e *exports) McpCall(
	ctx context.Context,
	name string,
	args string,
	built model.Context,
) (
	outcome runtime.ToolOutcome,
	err error,
) {
	entered, cancel, wired, err := e.enter(ctx, built)
	if err != nil {
		return outcome, err
	}
	defer cancel()
	return settled[runtime.ToolOutcome](e.instance.Call(entered, exportMcpCall, name, args, wired))
}
