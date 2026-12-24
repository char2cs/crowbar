package space

import (
	"github.com/char2cs/crowbar/api/tests/migration/legacy"
)

type WorkspaceSpec struct {
	Project       legacy.Project
	Repo          legacy.Repository
	NodeParent    string
	FiledUnder    string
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
