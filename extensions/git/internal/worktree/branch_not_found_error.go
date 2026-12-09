package worktree

type BranchNotFoundError struct {
	Ref string
}

func (e *BranchNotFoundError) Error() string {
	return "branch not found: " + e.Ref
}
