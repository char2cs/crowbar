package scan

type Position struct {
	Path      string `json:"path"`
	Untracked bool   `json:"untracked"`
}
