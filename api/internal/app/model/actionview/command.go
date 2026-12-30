package actionview

type Command struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Icon       string   `json:"icon,omitempty"`
	When       []string `json:"when"`
	Keybinding string   `json:"keybinding"`
	Opens      *Opens   `json:"opens,omitempty"`
}
