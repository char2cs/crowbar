package workbench

type PaneEntry struct {
	ID       string `json:"id"`
	Tab      string `json:"tab"`
	Kind     string `json:"kind"`
	Title    string `json:"title"`
	Focused  bool   `json:"focused"`
	Selected bool   `json:"selected"`
}
