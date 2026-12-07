package command

type payload struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Root         string `json:"root"`
	Emoji        string `json:"emoji,omitempty"`
	HasImage     bool   `json:"hasImage,omitempty"`
	ImageVersion int64  `json:"imageVersion,omitempty"`
	Order        int    `json:"order"`
}
