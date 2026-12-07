package spec

const DeliveryRestartTUI = "restart_tui"

type PromptSubmitSpec struct {
	Strategy      string             `yaml:"strategy"`
	Fresh         InjectSteps        `yaml:"fresh"`
	Resume        InjectSteps        `yaml:"resume"`
	LeadingSigils *LeadingSigilsSpec `yaml:"leading_sigils"`
	Type          *PromptTypeSpec    `yaml:"type"`
}
