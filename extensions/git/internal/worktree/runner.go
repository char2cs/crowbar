package worktree

type Runner interface {
	Run(req Request) (result Result, err error)
}
