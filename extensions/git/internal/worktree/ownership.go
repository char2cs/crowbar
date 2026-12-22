package worktree

type Ownership func() (
	paths []string,
	err error,
)
