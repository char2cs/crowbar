package fault

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

type StartFunc func(ctx context.Context, spec engine.Spec) (Engine, error)

func StartProcess(
	ctx context.Context,
	spec engine.Spec,
) (
	started Engine,
	err error,
) {
	process, err := engine.Start(ctx, spec)
	if err != nil {
		return nil, fmt.Errorf("start process: %w", err)
	}
	return process, nil
}
