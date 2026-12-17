package domain

type ActivityChoiceOption struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Label       string `json:"label,omitempty"`
	Description string `json:"description,omitempty"`
	Reason      bool   `json:"reason,omitempty"`
}
