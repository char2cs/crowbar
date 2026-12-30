package port

type Defaults interface {
	DefaultBranch(repo string) string
}
