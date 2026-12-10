package contract

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func (t *Threads) Delete(
	ctx context.Context,
	id string,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	return importResult(runtime.Unit{}, t.delete(ctx, domain.ThreadID(id))), nil
}

func (t *Threads) delete(
	ctx context.Context,
	id domain.ThreadID,
) error {
	if _, err := t.authorize(ctx, startsFromUser, deleteRefusal); err != nil {
		return err
	}
	info, err := t.ports.Reader.Get(ctx, id)
	if err != nil {
		return fmt.Errorf(threadsFailure, "get", err)
	}
	listed, err := t.sits(ctx, info)
	if err != nil {
		return err
	}
	if !listed {
		return model.Denied{Denial: model.Refused{Reason: outOfScope}}
	}
	if err = t.ports.Deleter.Delete(ctx, id); err != nil {
		return deleteFailure(err)
	}
	return nil
}

func deleteFailure(
	err error,
) error {
	if problem.CodeOf(err) == problem.OperationRunning {
		return model.Denied{Denial: model.Refused{Reason: err.Error()}}
	}
	return fmt.Errorf(threadsFailure, "delete", err)
}
