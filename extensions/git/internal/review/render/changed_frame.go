package render

type ChangedFrame struct {
	Workspace string            `json:"workspace"`
	Marked    map[string]string `json:"marked,omitempty"`
	Cleared   []string          `json:"cleared,omitempty"`
}
