package extension

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const crashAction = "crash"

var errCrashRequested = errors.New("crash requested")

func (e *Extension) Crash(
	ctx context.Context,
	id extension.ID,
) error {
	_, err := e.standard(ctx, id, requestCrash)
	if !errors.Is(err, model.ErrFailed) {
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
