package origin

type Defaults interface {
	DefaultBranch(repo string) string
}
