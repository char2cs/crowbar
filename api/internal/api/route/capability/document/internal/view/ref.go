package view

type Ref struct {
	Authority string `json:"authority"`
	ThreadID  string `json:"workspaceId,omitempty"`
	SpaceID   string `json:"space,omitempty"`
	FolderID  string `json:"folder,omitempty"`
	Path      string `json:"path"`
}
