package activity

type ChoiceQuestion struct {
	ID    string `json:"id"`
	Title string `json:"title,omitempty"`

	Text    string         `json:"text,omitempty"`
	Multi   bool           `json:"multi,omitempty"`
	Options []ChoiceOption `json:"options,omitempty"`
}
