package record

type Keys interface {
	Root(key string) (
		root string,
		found bool,
	)
	Worktree(
		root string,
		path string,
	) string
}
