//go:build testhooks

package internal

import "context"

func WithClock(
	clock Clock,
) Option {
	return func(o *rootOpts) {
		o.clock = clock
	}
}

func WithCommitHook(
	hook func(fact string),
) Option {
	return func(o *rootOpts) {
		o.commitHook = hook
	}
}

func WithExtensionCrash(
	bind func(run func(ctx context.Context, id string) error),
) Option {
	return func(o *rootOpts) {
		o.crashBind = bind
	}
}
