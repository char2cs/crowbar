package lock

type Kind string

const (
	KindWorktree    Kind = "worktree"
	KindPlaceholder Kind = "placeholder"
	KindRepo        Kind = "repo"
)
