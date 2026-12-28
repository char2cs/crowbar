package agent

type Provider struct {
	ID          string
	DisplayName string
	Icon        string
	Custom      bool
	Connected   bool
	Enabled     bool
	MCPEnabled  bool

	MCPSupported bool

	SignIn string

	Compaction bool

	ShellStop bool

	Hotswap     bool
	HasTerminal bool

	PromptAcceptsDuring []string

	TerminalStartHere bool

	ModelSelect  bool
	EffortSelect bool

	ActivityEvents []string

	Models  []string
	Efforts map[string][]string

	DefaultModel string

	DefaultEfforts map[string]string

	PermissionLevels []string
}
