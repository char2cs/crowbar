package migration

import "time"

const legacyChatTypeLead = "branch"

type legacyChatRecord struct {
	ID                      string    `json:"id"`
	Type                    string    `json:"type"`
	WorkspaceRef            string    `json:"workspaceId"`
	IsWorkspaceOwner        bool      `json:"ownsWorkspace,omitempty"`
	Title                   string    `json:"title"`
	TitleLocked             bool      `json:"titleLocked"`
	CreatedAt               time.Time `json:"createdAt"`
	RepositoryID            string    `json:"repoId,omitempty"`
	Model                   string    `json:"model,omitempty"`
	Effort                  string    `json:"effort,omitempty"`
	PermissionLevel         string    `json:"permissionLevel,omitempty"`
	PermissionLevelExplicit bool      `json:"permissionLevelExplicit,omitempty"`
	Surface                 string    `json:"surface,omitempty"`
	ProviderID              string    `json:"providerId,omitempty"`
	ParentID                string    `json:"-"`
	Order                   int       `json:"-"`
}
