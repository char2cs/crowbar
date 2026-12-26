package worktree

type Ownership interface {
	Created() (
		paths []string,
		err error,
	)
	Stored(repo string) (
		paths []string,
		err error,
	)
}
