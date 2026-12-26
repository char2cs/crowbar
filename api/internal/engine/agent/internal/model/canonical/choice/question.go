package choice

type Question struct {
	ID    string
	Title string

	Text    string
	Multi   bool
	Options []Option
}
