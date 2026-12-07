package spec

const TerminalPromptTrust = "workspace_trust"

type TerminalPromptSpec struct {
	Kind    string                     `yaml:"kind"`
	Needle  string                     `yaml:"needle"`
	Answers []TerminalPromptAnswerSpec `yaml:"answers"`
	Cursor  string                     `yaml:"cursor"`
	Down    string                     `yaml:"down"`
	Up      string                     `yaml:"up"`
}

func KnownTerminalPromptKind(kind string) bool {
	return kind == TerminalPromptTrust
}
