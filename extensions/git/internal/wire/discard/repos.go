package discard

type repos struct {
	defaults Defaults
}

func (r repos) DefaultBranch(root string) (
	branch string,
	err error,
) {
	return r.defaults.DefaultBranch(root), nil
}
