package script

type Tool struct {
	ID             string         `yaml:"id"`
	Name           string         `yaml:"name"`
	Kind           string         `yaml:"kind"`
	Target         string         `yaml:"target"`
	Title          string         `yaml:"title"`
	Input          map[string]any `yaml:"input"`
	SpawnsScope    string         `yaml:"spawns_scope"`
	AddressesScope string         `yaml:"addresses_scope"`
	Ask            *Ask           `yaml:"ask"`
	ToolMCP        `yaml:",inline"`
	ToolEdit       `yaml:",inline"`
	ToolShell      `yaml:",inline"`
	ToolOutcome    `yaml:",inline"`
}

func (t Tool) Validate() error {
	if err := requireText("name", t.Name); err != nil {
		return err
	}
	if t.Ask == nil {
		return nil
	}
	return t.Ask.Validate()
}
