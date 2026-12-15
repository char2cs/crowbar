package discard

type Defaults interface {
	DefaultBranch(repo string) string
}
