package migration

type corpusWorkspaceSpec struct {
	Project       legacyProject
	Repo          legacyRepository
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
