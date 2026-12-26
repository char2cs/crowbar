package config

type Texts struct {
	prompts Prompts
}

func NewTexts(
	prompts Prompts,
) Texts {
	return Texts{prompts: prompts}
}

func (t Texts) HandoffPointer() string {
	return t.prompts.HandoffPointer
}

func (t Texts) CapabilitiesInstruction() string {
	return t.prompts.CapabilitiesInstruction
}

func (t Texts) Wrapper() string {
	return t.prompts.HandoffWrapper
}

func (t Texts) ResumeWrapper() string {
	return t.prompts.HandoffResumeWrapper
}

func (t Texts) Lineage() string {
	return t.prompts.ThreadLineage
}
