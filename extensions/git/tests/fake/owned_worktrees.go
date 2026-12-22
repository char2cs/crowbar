package fake

func OwnedWorktrees(paths ...string) func() (
	owned []string,
	err error,
) {
	return func() (
		owned []string,
		err error,
	) {
		return paths, nil
	}
}
