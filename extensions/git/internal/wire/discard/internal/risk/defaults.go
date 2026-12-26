package risk

type Defaults interface {
	DefaultBranch(repo string) string
}
