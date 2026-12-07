package migration

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	gitdomain "github.com/char2cs/crowbar/api/internal/domain/git"
)

type corpusWorkspaceSpec struct {
	Project       domain.Project
	Repo          domain.Repository
	NodeParent    string
	ForkParent    string
	Branch        string
	Status        domain.WorkspaceStatus
	Provisioning  domain.WorkspaceProvisioning
	HeldByPath    string
	Strategy      gitdomain.MergeStrategy
	LockOverride  *bool
	CreatedBranch bool
	PathMissing   bool
}
