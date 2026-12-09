package branchout

type Keys interface {
	Parse(key string) (
		owner Owner,
		found bool,
	)
	Worktree(
		root string,
		path string,
	) string
}
