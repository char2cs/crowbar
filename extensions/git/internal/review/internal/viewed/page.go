package viewed

type Page struct {
	Workspace string            `json:"workspace"`
	Marks     map[string]string `json:"marks"`
	Next      *string           `json:"next"`
}
