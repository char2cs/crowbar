package domain

type DocumentRef struct {
	Authority   DocumentAuthority `json:"authority"`
	WorkspaceID string            `json:"workspaceId,omitempty"`
	Path        string            `json:"path"`
}
