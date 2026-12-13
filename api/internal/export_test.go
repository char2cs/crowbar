package internal

import "log/slog"

func WithMigrateLog(
	l *slog.Logger,
) Option {
	return func(o *rootOpts) {
		o.migrateLog = l
	}
}

func WithClock(
	clock Clock,
) Option {
	return func(o *rootOpts) {
		o.clock = clock
	}
}
