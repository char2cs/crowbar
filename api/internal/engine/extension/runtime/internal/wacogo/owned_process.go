package wacogo

import "context"

type ownedProcess struct {
	Process
	owner *handleSet
}

func (process ownedProcess) Run(
	ctx context.Context,
	cmd ProcessCommand,
) (
	result Result[ProcessChild, Error],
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
