package internal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter"
)

func openAdapter(
	e env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	in.adapters, err = adapter.New(append(
		[]adapter.Option{adapter.WithHomeDir(e.home.Root()), adapter.WithClock(e.clock.Now)},
		commitHookOptions(e.cfg.commitHook)...,
	)...)
	if err != nil {
		return layers{}, nil, err
	}
	adapters := in.adapters
	return in, func(context.Context) error { return adapters.Close() }, nil
}

func commitHookOptions(
	hook func(fact string),
) []adapter.Option {
	if hook == nil {
		return nil
	}
	return []adapter.Option{adapter.WithCommitHook(hook)}
}
