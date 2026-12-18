package domain

type ActivityChoiceQuestion struct {
	ID    string `json:"id"`
	Title string `json:"title,omitempty"`

	Text    string                 `json:"text,omitempty"`
	Multi   bool                   `json:"multi,omitempty"`
	Options []ActivityChoiceOption `json:"options,omitempty"`
}
