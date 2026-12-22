package choice

type Question struct {
	ID    string `json:"id"`
	Title string `json:"title,omitempty"`

	Text    string   `json:"text,omitempty"`
	Multi   bool     `json:"multi,omitempty"`
	Options []Option `json:"options,omitempty"`
}
