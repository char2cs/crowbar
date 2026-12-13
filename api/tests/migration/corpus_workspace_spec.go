package migration

import (
	gitdomain "github.com/char2cs/crowbar/api/internal/domain/git"
)

type corpusWorkspaceSpec struct {
	Project       legacyProject
	Repo          legacyRepository
	NodeParent    string
	ForkParent    string
	Branch        string
	Status        string
	Provisioning  string
	HeldByPath    string
	Strategy      gitdomain.MergeStrategy
	LockOverride  *bool
	CreatedBranch bool
	PathMissing   bool
}
