package provider

type TerminalPrompt struct {
	Kind string

	Needle string

	Answers []TerminalPromptAnswer
}
