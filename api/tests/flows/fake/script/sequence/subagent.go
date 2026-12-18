package sequence

type Subagent struct {
	ID         string `yaml:"id"`
	Title      string `yaml:"title"`
	Type       string `yaml:"type"`
	Status     string `yaml:"status"`
	Steps      []Step `yaml:"steps"`
	Result     string `yaml:"result"`
	Tokens     int    `yaml:"tokens"`
	ToolUses   int    `yaml:"tool_uses"`
	DurationMS int    `yaml:"duration_ms"`
}

func (s Subagent) Validate() error {
	return ValidateSteps(s.Steps)
}
