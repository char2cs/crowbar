package inject

type Spec struct {
	At         string         `yaml:"at"`
	Call       string         `yaml:"call"`
	Send       map[string]any `yaml:"send"`
	Steps      Steps          `yaml:"steps"`
	PromptLead string         `yaml:"prompt_lead"`
}
