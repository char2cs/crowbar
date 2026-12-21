package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/wire"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const unexpectedResult = "guest returned an unexpected result"

type Exports struct {
	contract *Contract
	instance guest.Instance
	clock    scope.ContextClock
}

func (c *Contract) Exports(
	instance guest.Instance,
) *Exports {
	return &Exports{contract: c, instance: instance, clock: c.clock}
}

func (e *Exports) enter(
	ctx context.Context,
	built model.Context,
) (
	entered context.Context,
	cancel context.CancelFunc,
	wired wittypes.Context,
	err error,
) {
	return e.enterWith(ctx, built, e.contract.callState(built))
}

func (e *Exports) enterWith(
	ctx context.Context,
	built model.Context,
	state *callstate.CallState,
) (
	entered context.Context,
	cancel context.CancelFunc,
	wired wittypes.Context,
	err error,
) {
	wired, err = wire.WireContext(built)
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
	result, err := first[witabi.Result[O, wittypes.Error]](results)
	if err != nil {
		return ok, err
	}
	if result.Failed {
		return ok, wireFailure(result.Err)
	}
	return result.Ok, nil
}

func settledText(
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
