package script

type MCP struct {
	Tool string         `yaml:"tool"`
	Args map[string]any `yaml:"args"`
	Show *bool          `yaml:"show"`
}

func (m MCP) Validate() error {
	return requireText("tool", m.Tool)
}

func (m MCP) Shown() bool {
	return m.Show == nil || *m.Show
}
