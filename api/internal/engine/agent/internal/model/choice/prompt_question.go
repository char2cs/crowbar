package choice

type PromptQuestion struct {
	ID    string
	Title string

	Text    string
	Multi   bool
	Options []Option
}
