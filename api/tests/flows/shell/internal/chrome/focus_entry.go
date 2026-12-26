package chrome

type FocusEntry struct {
	Pane    *string `json:"pane"`
	Tab     *string `json:"tab"`
	Section string  `json:"section"`
}
