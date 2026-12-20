package internal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func openRepositories(
	ctx context.Context,
	e stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	in.Repos, err = app.NewRepositories(ctx, in.Adapters, e.Clock)
	if err != nil {
		return stack.Layers{}, nil, err
	}
	bindExpiredLeases(e.Config.BindLeases, in.Repos.OperationReader, e.Clock)
	repos := in.Repos
	return in, func(context.Context) error {
		repos.Close()
		return nil
	}, nil
}
