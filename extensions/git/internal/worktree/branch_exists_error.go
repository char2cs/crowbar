package worktree

type BranchExistsError struct {
	Branch string
	Cause  error
}

func (e *BranchExistsError) Error() string {
	return "branch " + e.Branch + " already exists: " + e.Cause.Error()
}

func (e *BranchExistsError) Unwrap() error {
	return e.Cause
}
