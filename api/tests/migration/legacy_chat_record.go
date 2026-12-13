package migration

import "time"

const (
	legacyChatTypeChat    = "chat"
	legacyChatTypeBranch  = "branch"
	legacySurfaceTerminal = "terminal"
)

type legacyChatRecord struct {
	ID                      string    `json:"id"`
	Type                    string    `json:"type"`
	WorkspaceID             string    `json:"workspaceId"`
	OwnsWorkspace           bool      `json:"ownsWorkspace,omitempty"`
	Title                   string    `json:"title"`
	TitleLocked             bool      `json:"titleLocked"`
	CreatedAt               time.Time `json:"createdAt"`
	RepoID                  string    `json:"repoId,omitempty"`
	Model                   string    `json:"model,omitempty"`
	Effort                  string    `json:"effort,omitempty"`
	PermissionLevel         string    `json:"permissionLevel,omitempty"`
	PermissionLevelExplicit bool      `json:"permissionLevelExplicit,omitempty"`
	Surface                 string    `json:"surface,omitempty"`
	ProviderID              string    `json:"providerId,omitempty"`
	ParentID                string    `json:"-"`
	Order                   int       `json:"-"`
}
