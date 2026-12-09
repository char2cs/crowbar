package provision

type BranchExistsError struct {
	Branch string
}

func (e *BranchExistsError) Error() string {
	return "branch " + e.Branch + " already exists"
}
