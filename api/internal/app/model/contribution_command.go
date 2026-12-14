package model

type ContributionCommand struct {
	ID         string             `json:"id"`
	Title      string             `json:"title"`
	When       string             `json:"when"`
	Keybinding string             `json:"keybinding"`
	Opens      *ContributionOpens `json:"opens,omitempty"`
}
