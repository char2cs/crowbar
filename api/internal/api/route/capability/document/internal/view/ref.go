package view

type Ref struct {
	Authority string `json:"authority"`
	ThreadID  string `json:"workspaceId,omitempty"`
	SpaceID   string `json:"space,omitempty"`
	Path      string `json:"path"`
	Version   string `json:"version,omitempty"`
}
