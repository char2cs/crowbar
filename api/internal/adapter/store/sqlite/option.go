package sqlite

type Option func(*openConfig)

func WithCommitHook(
	hook func(fact string),
) Option {
	return func(c *openConfig) {
		c.commitHook = hook
	}
}

func configOf(
	opts []Option,
) (
	cfg openConfig,
) {
	for _, o := range opts {
		o(&cfg)
	}
	return cfg
}
