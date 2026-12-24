package exporter

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const unexpectedResult = "guest returned an unexpected result"

type invoker struct {
	owner    string
	states   stateSource
	instance lapsingInstance
	clock    scope.ContextClock
}

func (e *invoker) enter(
	ctx context.Context,
	built model.Context,
) (
	entered context.Context,
	cancel context.CancelFunc,
	wired wittypes.Context,
	err error,
) {
	return e.enterWith(ctx, built, e.states.CallState(built))
}

func (e *invoker) enterWith(
	ctx context.Context,
	built model.Context,
	state callstate.State,
) (
	entered context.Context,
	cancel context.CancelFunc,
	wired wittypes.Context,
	err error,
) {
	wired, err = scope.WireContext(built)
	if err != nil {
		state.Release()
		return ctx, func() {}, wired, err
	}
	bounded, stop := bound.Within(ctx, built)
	cancel = func() {
		stop()
		state.Release()
	}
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
	owner string,
	results []any,
	callErr error,
) (
	ok O,
	err error,
) {
	if callErr != nil {
		return ok, callErr
	}
	result, err := first[witabi.Result[O, wittypes.Error]](results)
	if err != nil {
		return ok, err
	}
	if result.Failed {
		return ok, wireFailure(owner, result.Err)
	}
	return result.Ok, nil
}

func answered[O any](
	ctx context.Context,
	e *invoker,
	export string,
	args ...any,
) (
	ok O,
	err error,
) {
	results, callErr := e.instance.Call(ctx, export, args...)
	ok, err = settled[O](e.owner, results, callErr)
	if callErr == nil && errors.Is(err, verdict.ErrNeedsApproval) {
		return ok, errors.Join(err, e.instance.lapse(ctx, err))
	}
	return ok, err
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
	result, err := first[witabi.Result[witabi.Unit, string]](results)
	if err != nil {
		return err
	}
	if result.Failed {
		return fault.Failed{Reason: result.Err}
	}
	return nil
}

const exportAction = "action"

func (e *invoker) Action(
	ctx context.Context,
	id string,
	built model.Context,
	values string,
) (
	result wittypes.ActionResult,
	err error,
) {
	return e.act(ctx, id, built, values, e.states.CallState(built))
}

func (e *invoker) Prepare(
	ctx context.Context,
	id string,
	built model.Context,
	values string,
) (
	result wittypes.ActionResult,
	err error,
) {
	return e.act(ctx, id, built, values, e.states.PrepareState(built))
}

func (e *invoker) act(
	ctx context.Context,
	id string,
	built model.Context,
	values string,
	state callstate.State,
) (
	result wittypes.ActionResult,
	err error,
) {
	entered, cancel, wired, err := e.enterWith(ctx, built, state)
	if err != nil {
		return result, err
	}
	defer cancel()
	return answered[wittypes.ActionResult](entered, e, exportAction, id, wired, values)
}

const unknownFailure = "guest returned an unknown error"

func wireFailure(
	owner string,
	wired wittypes.Error,
) (
	err error,
) {
	return model.GuestReason{Err: wireFault(owner, wired), Said: wireWords(wired)}
}

func wireWords(
	wired wittypes.Error,
) (
	said string,
) {
	switch value := wired.(type) {
	case wittypes.ErrorDenied:
		refusal, _ := value.Value.(wittypes.DenialRefused)
		return refusal.Value
	case wittypes.ErrorUnavailable:
		return value.Value
	case wittypes.ErrorInvalid:
		return value.Value
	case wittypes.ErrorNotFound:
		return value.Value
	case wittypes.ErrorFailed:
		return value.Value
	}
	return ""
}

func wireFault(
	owner string,
	wired wittypes.Error,
) (
	err error,
) {
	switch value := wired.(type) {
	case wittypes.ErrorDenied:
		return wireDenied(owner, value.Value)
	case wittypes.ErrorUnavailable:
		return fault.Unavailable{Reason: value.Value}
	case wittypes.ErrorInvalid:
		return fault.Invalid{Reason: value.Value}
	case wittypes.ErrorNotFound:
		return fault.NotFound{What: value.Value}
	case wittypes.ErrorConflict:
		return storageop.Conflict{Revision: value.Value}
	case wittypes.ErrorTimeout:
		return fault.ErrTimeout
	case wittypes.ErrorCancelled:
		return fault.ErrCancelled
	case wittypes.ErrorFailed:
		return fault.Failed{Reason: value.Value}
	case wittypes.ErrorFull:
		return ceiling.ErrFull
	}
	return fault.Failed{Reason: unknownFailure}
}

func wireDenied(
	owner string,
	denial wittypes.Denial,
) (
	err error,
) {
	switch value := denial.(type) {
	case wittypes.DenialRefused:
		return verdict.Denied{Denial: verdict.Refuse(value.Value)}
	case wittypes.DenialNeedsApproval:
		return verdict.Denied{Denial: verdict.RequireApproval(owner, value.Value)}
	}
	return fault.Failed{Reason: unknownFailure}
}

const exportOnEvent = "on-event"

func (e *invoker) OnEvent(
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
	_, err = answered[witabi.Unit](entered, e, exportOnEvent, id, name, payload, wired)
	return err
}

const (
	exportActivate   = "activate"
	exportDeactivate = "deactivate"
)

func (e *invoker) Activate(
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

func (e *invoker) Deactivate(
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

func (e *invoker) Serve(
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
	return answered[string](entered, e, exportServe, iface, function, args, wired)
}

const (
	exportSlot       = "slot"
	slotNeedsContext = "slot needs at least one context"
)

func (e *invoker) Slot(
	ctx context.Context,
	surface string,
	builts []model.Context,
) (
	items [][]wittypes.SlotItem,
	err error,
) {
	if len(builts) == 0 {
		return nil, fault.Invalid{Reason: slotNeedsContext}
	}
	wired := make([]wittypes.Context, 0, len(builts))
	for _, built := range builts {
		one, wireErr := scope.WireContext(built)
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
	return first[[][]wittypes.SlotItem](results)
}

const exportMcpCall = "mcp-call"

func (e *invoker) McpCall(
	ctx context.Context,
	name string,
	args string,
	built model.Context,
) (
	outcome wittypes.ToolOutcome,
	err error,
) {
	entered, cancel, wired, err := e.enter(ctx, built)
	if err != nil {
		return outcome, err
	}
	defer cancel()
	return answered[wittypes.ToolOutcome](entered, e, exportMcpCall, name, args, wired)
}
