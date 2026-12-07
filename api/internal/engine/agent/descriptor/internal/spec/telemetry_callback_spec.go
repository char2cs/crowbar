package spec

type TelemetryCallbackSpec struct {
	Format     string                  `yaml:"format"`
	Fields     map[string]string       `yaml:"fields"`
	RateLimits []TelemetryRateLimitMap `yaml:"rate_limits"`
}
