package adapter

import "time"

type Option func(*adapterOpts)

func WithHomeDir(
	dir string,
) Option {
	return func(o *adapterOpts) {
		o.homeDir = dir
	}
}

func WithClock(
	now func() time.Time,
) Option {
	return func(o *adapterOpts) {
		o.clock = now
	}
}

func WithCommitHook(
	hook func(fact string),
) Option {
	return func(o *adapterOpts) {
		o.commitHook = hook
	}
}
