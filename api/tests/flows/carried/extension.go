package carried

type Extension struct {
	ID      string `json:"id"`
	Desired string `json:"desired"`
	Version string `json:"version"`
	Bundled bool   `json:"bundled"`
	Review  string `json:"review"`
	Staged  struct {
		Version string `json:"version"`
		Review  string `json:"review"`
	} `json:"staged"`
}
