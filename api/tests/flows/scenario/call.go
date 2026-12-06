package scenario

type Call struct {
	Action string         `yaml:"action"`
	Args   map[string]any `yaml:"args"`
	Expect map[string]any `yaml:"expect"`
}

func (c *Call) Validate() error {
	return requireText("action", c.Action)
}
