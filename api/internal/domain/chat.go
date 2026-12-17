package domain

import "time"

type Chat struct {
	ID          string    `json:"id"`
	Type        ChatType  `json:"type"`
	Title       string    `json:"title"`
	TitleLocked bool      `json:"titleLocked"`
	CreatedAt   time.Time `json:"createdAt"`

	Model  string `json:"model,omitempty"`
	Effort string `json:"effort,omitempty"`

	PermissionLevel string `json:"permissionLevel,omitempty"`

	PermissionLevelExplicit bool `json:"permissionLevelExplicit,omitempty"`

	Surface string `json:"surface,omitempty"`

	ProviderID string `json:"providerId,omitempty"`

	ParentID string `json:"-"`
	Order    int    `json:"-"`
}
