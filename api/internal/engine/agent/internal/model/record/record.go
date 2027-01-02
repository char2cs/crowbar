package record

import "time"

type Record struct {
	ID                      string    `json:"id"`
	SpaceID                 string    `json:"spaceId"`
	Title                   string    `json:"title"`
	TitleLocked             bool      `json:"titleLocked"`
	CreatedAt               time.Time `json:"createdAt"`
	Cwd                     string    `json:"cwd,omitempty"`
	ProviderID              string    `json:"providerId,omitempty"`
	Model                   string    `json:"model,omitempty"`
	Effort                  string    `json:"effort,omitempty"`
	PermissionLevel         string    `json:"permissionLevel,omitempty"`
	PermissionLevelExplicit bool      `json:"permissionLevelExplicit,omitempty"`
	Surface                 string    `json:"surface,omitempty"`
	State                   string    `json:"state,omitempty"`
	Reason                  string    `json:"reason,omitempty"`
	Prompt                  string    `json:"prompt,omitempty"`
	PromptID                string    `json:"promptId,omitempty"`
	CreatedBy               string    `json:"createdBy,omitempty"`
}
