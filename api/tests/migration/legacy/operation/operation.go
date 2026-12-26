package operation

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	GitPush       = "git.push"
	GitFetch      = "git.fetch"
	GitPull       = "git.pull"
	BranchImport  = "branch.import"
	WorkspaceSync = "workspace.sync"
	Accepted      = "accepted"
	Running       = "running"
	Failed        = "failed"
	Succeeded     = "succeeded"
)

type Operation struct {
	ID        string           `json:"id" gorm:"primaryKey"`
	Kind      string           `json:"kind"`
	Subject   EntityRef        `json:"subject" gorm:"embedded;embeddedPrefix:subject_"`
	ProjectID string           `json:"projectId" gorm:"index"`
	Label     string           `json:"label"`
	State     string           `json:"state"`
	Items     []Item           `json:"items" gorm:"serializer:json"`
	Error     *problem.Problem `json:"error,omitempty" gorm:"serializer:json"`
	Dismissed bool             `json:"dismissed"`
	Version   int              `json:"version"`
	CreatedAt time.Time        `json:"createdAt" gorm:"autoCreateTime:false"`
	UpdatedAt time.Time        `json:"updatedAt" gorm:"index;autoUpdateTime:false"`
}

func (Operation) TableName() string {
	return "operations"
}
