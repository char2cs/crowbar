package branchimport

type Defaults interface {
	DefaultBranch(repo string) string
}
