package config

type Prompts struct {
	CapabilitiesInstruction string `yaml:"capabilities_instruction"`
	ThreadLineage           string `yaml:"thread_lineage"`
	HandoffWrapper          string `yaml:"handoff_wrapper"`
	HandoffResumeWrapper    string `yaml:"handoff_resume_wrapper"`
	HandoffPointer          string `yaml:"handoff_pointer"`
}
