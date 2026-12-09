package branchout

type Kind string

const (
	KindRepo        Kind = "repo"
	KindWorktree    Kind = "worktree"
	KindPlaceholder Kind = "placeholder"
)
