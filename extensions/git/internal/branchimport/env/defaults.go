package env

type Defaults interface {
	DefaultBranch(repo string) string
}
