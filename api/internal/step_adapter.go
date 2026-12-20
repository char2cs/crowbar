package internal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func openAdapter(
	e stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	in.Adapters, err = adapter.New(append(
		[]adapter.Option{adapter.WithHomeDir(e.Home.Root()), adapter.WithClock(e.Clock.Now)},
		commitHookOptions(e.Config.CommitHook)...,
	)...)
	if err != nil {
		return stack.Layers{}, nil, err
	}
	adapters := in.Adapters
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
