package scope

type Kind string

const (
	KindWorktree    Kind = "worktree"
	KindPlaceholder Kind = "placeholder"
	KindRepo        Kind = "repo"
)
