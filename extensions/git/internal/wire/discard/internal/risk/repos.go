package risk

type Repos struct {
	Defaults Defaults
}

func (r Repos) DefaultBranch(root string) (
	branch string,
	err error,
) {
	return r.Defaults.DefaultBranch(root), nil
}
