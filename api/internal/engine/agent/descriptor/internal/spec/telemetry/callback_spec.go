package telemetry

type CallbackSpec struct {
	Format     string            `yaml:"format"`
	Fields     map[string]string `yaml:"fields"`
	RateLimits []RateLimitMap    `yaml:"rate_limits"`
}
