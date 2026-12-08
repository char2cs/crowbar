package port

type PromptTraits interface {
	PromptIsCommand(
		text string,
	) bool
	PromptLeadingSigils() (
		chars []string,
		escape string,
	)
	MatchInjectedPrompt(
		text string,
	) bool
}
