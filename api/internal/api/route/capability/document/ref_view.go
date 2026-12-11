package document

type refView struct {
	Authority string `json:"authority"`
	ThreadID  string `json:"workspaceId,omitempty"`
	Path      string `json:"path"`
}
