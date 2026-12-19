package workspace

import (
	"time"
)

const (
	KindHome           = "home"
	MergeStrategyMerge = "merge"
	StatusLocked       = "locked"
	StatusDeleted      = "deleted"
	Provisioned        = "provisioned"
	Placeholder        = "placeholder"
	Shared             = "shared"
)

type Workspace struct {
	ID            string    `json:"id"`
	RepositoryID  string    `json:"repoId"`
	ProjectID     string    `json:"projectId"`
	RefName       string    `json:"branch"`
	CheckoutPath  string    `json:"worktreePath"`
	ForkPointSha  string    `json:"forkPointSha"`
	ParentID      string    `json:"parentId,omitempty"`
	Status        string    `json:"status,omitempty"`
	MergeStrategy string    `json:"mergeStrategy"`
	Added         int       `json:"added"`
	Deleted       int       `json:"deleted"`
	PullURL       string    `json:"prUrl,omitempty"`
	PRTitle       string    `json:"prTitle,omitempty"`
	PullTargetRef string    `json:"prTargetBranch,omitempty"`
	LastActivity  time.Time `json:"lastActivity"`
	CreatedAt     time.Time `json:"createdAt"`
	Working       bool      `json:"working"`
	IsDefault     bool      `json:"isDefault,omitempty"`
	Kind          string    `json:"kind,omitempty"`
	HeldByPath    string    `json:"heldByPath,omitempty"`
	LockOverride  *bool     `json:"lockOverride,omitempty"`
	CreatedRef    bool      `json:"createdBranch,omitempty"`
	Provisioning  string    `json:"provisioning,omitempty"`
}
