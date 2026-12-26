package lineage

type Keys interface {
	Parse(key string) (
		owner Owner,
		found bool,
	)
	Placed(
		key string,
		path *string,
	) (
		owner Owner,
		found bool,
	)
	Worktree(
		root string,
		path string,
	) string
}
