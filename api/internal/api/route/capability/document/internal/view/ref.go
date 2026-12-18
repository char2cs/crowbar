package view

type Ref struct {
	Authority string `json:"authority"`
	ThreadID  string `json:"workspaceId,omitempty"`
	Path      string `json:"path"`
}
