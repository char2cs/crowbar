package actionview

type Command struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	When       []string `json:"when"`
	Keybinding string   `json:"keybinding"`
	Opens      *Opens   `json:"opens,omitempty"`
}
