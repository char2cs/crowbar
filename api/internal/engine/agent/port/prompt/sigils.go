package prompt

type Sigils interface {
	Strip(
		chars []string,
		escape string,
		chatID string,
		text string,
	) string
}
