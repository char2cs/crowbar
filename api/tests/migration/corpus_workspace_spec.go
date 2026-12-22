package migration

import (
	"github.com/char2cs/crowbar/api/tests/migration/legacy"
)

type corpusWorkspaceSpec struct {
	Project       legacy.Project
	Repo          legacy.Repository
	NodeParent    string
	ForkParent    string
	Branch        string
	Status        string
	Provisioning  string
	HeldByPath    string
	Strategy      string
	LockOverride  *bool
	CreatedBranch bool
	PathMissing   bool
}
