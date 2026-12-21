package option

import "github.com/char2cs/crowbar/api/internal/core/logring"

type Option func(*Config)

func WithHomeDir(
	dir string,
) Option {
	return func(o *Config) {
		o.HomeDir = dir
	}
}

func WithLogRing(
	ring logring.Ring,
) Option {
	return func(o *Config) {
		o.Logs = ring
	}
}
