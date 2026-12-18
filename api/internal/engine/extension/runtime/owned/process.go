package owned

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type ownedProcess struct {
	wit.Process
	owner *handleSet
}

func (process ownedProcess) Run(
	ctx context.Context,
	cmd wit.ProcessCommand,
) (
	result wit.Result[wit.ProcessChild, wit.Error],
	err error,
) {
	result, err = process.Process.Run(ctx, cmd)
	if err != nil || result.Failed {
		return result, err
	}
	child := &ownedChild{ProcessChild: result.Ok, owner: process.owner}
	process.owner.track(child)
	result.Ok = child
	return result, nil
}
