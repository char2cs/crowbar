package contribution

type Command struct {
	ID         string
	Title      string
	When       string
	Keybinding string
	Opens      *Opens
}
