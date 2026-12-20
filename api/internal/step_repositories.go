package internal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app"
)

func openRepositories(
	ctx context.Context,
	e env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	in.repos, err = app.NewRepositories(ctx, in.adapters, e.clock)
	if err != nil {
		return layers{}, nil, err
	}
	bindExpiredLeases(e.cfg.bindLeases, in.repos.Operation.Reader, e.clock)
	repos := in.repos
	return in, func(context.Context) error {
		repos.Close()
		return nil
	}, nil
}
