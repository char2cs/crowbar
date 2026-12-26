package operationhost

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/operationport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witoperations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/operations"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const handleFailure = "contract: operation %s: %s: %w"

type operationHandle struct {
	id    string
	ports operationport.OperationsPorts
}

func (h *operationHandle) Id(
	_ context.Context,
) (
	id string,
	err error,
) {
	return h.id, nil
}

func (h *operationHandle) SaveState(
	ctx context.Context,
	state string,
) error {
	if err := h.live(ctx); err != nil {
		return fmt.Errorf(handleFailure, h.id, "save-state", err)
	}
	if err := h.ports.Lease.SaveState(ctx, h.id, json.RawMessage(state)); err != nil {
		return fmt.Errorf(handleFailure, h.id, "save-state", err)
	}
	return nil
}

func (h *operationHandle) Progress(
	ctx context.Context,
	percent *uint8,
	text string,
) error {
	if err := h.live(ctx); err != nil {
		return fmt.Errorf(handleFailure, h.id, "progress", err)
	}
	if err := h.ports.Lease.Progress(ctx, h.id, percent, text); err != nil {
		return fmt.Errorf(handleFailure, h.id, "progress", err)
	}
	return nil
}

func (h *operationHandle) Cancelled(
	ctx context.Context,
) (
	cancelled bool,
	err error,
) {
	cancelled, err = h.ports.Cancel.Cancelled(ctx, h.id)
	if err != nil {
		return false, fmt.Errorf(handleFailure, h.id, "cancelled", err)
	}
	return cancelled, nil
}

func (h *operationHandle) Finish(
	ctx context.Context,
	outcome witoperations.Outcome,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	if err = h.live(ctx); err != nil {
		return witresult.ImportResult(witabi.Unit{}, err), nil
	}
	return witresult.ImportResult(witabi.Unit{}, h.finish(ctx, outcome)), nil
}

func (h *operationHandle) live(
	ctx context.Context,
) error {
	cancelled, err := h.ports.Cancel.Cancelled(ctx, h.id)
	if err != nil {
		return err
	}
	if cancelled {
		return fault.ErrCancelled
	}
	return nil
}

func (h *operationHandle) finish(
	ctx context.Context,
	outcome witoperations.Outcome,
) error {
	if failure, failed := outcome.(witoperations.OutcomeFailed); failed {
		return h.ports.Finisher.Fail(ctx, h.id, failure.Value)
	}
	succeeded, _ := outcome.(witoperations.OutcomeSucceeded)
	return h.ports.Finisher.Succeed(ctx, h.id, scope.Text(succeeded.Value))
}

func (h *operationHandle) Drop(
	_ context.Context,
) error {
	return nil
}
