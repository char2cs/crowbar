//go:build testhooks

package option

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
)

func WithClock(
	clock Clock,
	metered budget.Clock,
) Option {
	return func(o *Config) {
		o.Clock = clock
		o.Budget = metered
	}
}

func WithAlarms(
	open func() (broker.AlarmTimer, error),
) Option {
	return func(o *Config) {
		o.Alarms = open
	}
}

func WithCommitHook(
	hook func(fact string),
) Option {
	return func(o *Config) {
		o.CommitHook = hook
	}
}

func WithExtensionCrash(
	bind func(run func(ctx context.Context, id string) error),
) Option {
	return func(o *Config) {
		o.CrashBind = bind
	}
}

func WithBusIdle(
	bind func(
		idle BusIdle,
		rest BusIdle,
	),
) Option {
	return func(o *Config) {
		o.BindIdle = bind
	}
}

func WithExpiredLeases(
	bind func(count ExpiredLeases),
) Option {
	return func(o *Config) {
		o.BindLeases = bind
	}
}
