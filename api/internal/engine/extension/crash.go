package extension

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const crashAction = "crash"

var errCrashRequested = errors.New("crash requested")

func (e *Extension) Crash(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	_, err := e.standard(ctx, id, requestCrash)
	if !errors.Is(err, fault.ErrFailed) {
		return err
	}
	e.containment.Restart(id)
	return nil
}

func requestCrash(
	_ context.Context,
) (
	results []any,
	err error,
) {
	return nil, &runtime.CrashError{Action: crashAction, Cause: errCrashRequested}
}
