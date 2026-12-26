package where

type Where string

const (
	Worktree  Where = "this-worktree"
	NewBranch Where = "new-branch"
	Import    Where = "import"
)
