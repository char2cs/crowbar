package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const unexpectedResult = "guest returned an unexpected result"

type Exports struct {
	instance runtime.Instance
	clock    ContextClock
}

func (c *Contract) Exports(
	instance runtime.Instance,
) *Exports {
	return &Exports{instance: instance, clock: c.clock}
}

func (e *Exports) enter(
	ctx context.Context,
	built model.Context,
) (
	entered context.Context,
	cancel context.CancelFunc,
	wired runtime.Context,
	err error,
) {
	wired, err = wireContext(built)
	if err != nil {
		return ctx, func() {}, wired, err
	}
	bounded, cancel := Within(ctx, built)
	return Bind(bounded, built), cancel, wired, nil
}

func first[T any](
	results []any,
) (
	value T,
	err error,
) {
	if len(results) != 1 {
		return value, model.Failed{Reason: unexpectedResult}
	}
	value, isExpected := results[0].(T)
	if !isExpected {
		return value, model.Failed{Reason: unexpectedResult}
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

func settledText(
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
		return model.Failed{Reason: result.Err}
	}
	return nil
}
