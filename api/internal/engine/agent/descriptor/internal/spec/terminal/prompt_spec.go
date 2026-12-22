package terminal

const PromptTrust = "workspace_trust"

type PromptSpec struct {
	Kind    string             `yaml:"kind"`
	Needle  string             `yaml:"needle"`
	Answers []PromptAnswerSpec `yaml:"answers"`
	Cursor  string             `yaml:"cursor"`
	Down    string             `yaml:"down"`
	Up      string             `yaml:"up"`
}

func KnownPromptKind(kind string) bool {
	return kind == PromptTrust
}
