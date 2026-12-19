//go:build testhooks

package internal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
)

func WithClock(
	clock Clock,
	budget budget.Clock,
) Option {
	return func(o *rootOpts) {
		o.clock = clock
		o.budget = budget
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
