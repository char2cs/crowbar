package port

type PromptSigils interface {
	Strip(
		chars []string,
		escape string,
		chatID string,
		text string,
	) string
}
