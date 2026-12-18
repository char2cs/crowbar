package terminal

type Prompt struct {
	Kind string

	Needle string

	Answers []PromptAnswer
}
