package command

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func ReadState(
	ctx context.Context,
	ops store.Operations,
	id string,
) (
	state json.RawMessage,
	err error,
) {
	found, err := ops.ByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if found == nil {
		return nil, problem.New(problem.NotFound, "no operation "+id)
	}
	return found.RetryState, nil
}
