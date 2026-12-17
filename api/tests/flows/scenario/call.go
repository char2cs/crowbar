package scenario

type Call struct {
	Action   string            `yaml:"action"`
	Args     map[string]any    `yaml:"args"`
	Headers  map[string]string `yaml:"headers"`
	Expect   map[string]any    `yaml:"expect"`
	Contains map[string]any    `yaml:"contains"`
	Ordered  map[string]any    `yaml:"ordered"`
}

func (c *Call) Validate() error {
	return requireText("action", c.Action)
}
