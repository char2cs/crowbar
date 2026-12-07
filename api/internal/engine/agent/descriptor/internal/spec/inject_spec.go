package spec

type InjectSpec struct {
	At         string         `yaml:"at"`
	Call       string         `yaml:"call"`
	Send       map[string]any `yaml:"send"`
	Steps      InjectSteps    `yaml:"steps"`
	PromptLead string         `yaml:"prompt_lead"`
}
