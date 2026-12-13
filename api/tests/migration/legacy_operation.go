package migration

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	legacyOpGitPush       = "git.push"
	legacyOpGitFetch      = "git.fetch"
	legacyOpGitPull       = "git.pull"
	legacyOpBranchImport  = "branch.import"
	legacyOpWorkspaceSync = "workspace.sync"
	legacyOpAccepted      = "accepted"
	legacyOpRunning       = "running"
	legacyOpFailed        = "failed"
	legacyOpSucceeded     = "succeeded"
)

type legacyOperation struct {
	ID        string                `json:"id" gorm:"primaryKey"`
	Kind      string                `json:"kind"`
	Subject   legacyEntityRef       `json:"subject" gorm:"embedded;embeddedPrefix:subject_"`
	ProjectID string                `json:"projectId" gorm:"index"`
	Label     string                `json:"label"`
	State     string                `json:"state"`
	Items     []legacyOperationItem `json:"items" gorm:"serializer:json"`
	Error     *problem.Problem      `json:"error,omitempty" gorm:"serializer:json"`
	Dismissed bool                  `json:"dismissed"`
	Version   int                   `json:"version"`
	CreatedAt time.Time             `json:"createdAt" gorm:"autoCreateTime:false"`
	UpdatedAt time.Time             `json:"updatedAt" gorm:"index;autoUpdateTime:false"`
}

func (legacyOperation) TableName() string {
	return "operations"
}
