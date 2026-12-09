package provision

type Where string

const (
	WhereWorktree  Where = "this-worktree"
	WhereNewBranch Where = "new-branch"
	WhereImport    Where = "import"
)
