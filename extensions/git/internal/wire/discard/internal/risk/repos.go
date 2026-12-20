package risk

type repos struct {
	Defaults Defaults
}

func (r repos) DefaultBranch(root string) (
	branch string,
	err error,
) {
	return r.Defaults.DefaultBranch(root), nil
}
