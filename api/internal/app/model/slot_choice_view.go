package model

type SlotChoiceView struct {
	Value   string  `json:"value"`
	Label   string  `json:"label"`
	Icon    *string `json:"icon,omitempty"`
	Enabled bool    `json:"enabled"`
}
