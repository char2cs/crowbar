package repo

type Worktree struct {
	Path     string
	Branch   string
	Prunable bool
	Locked   bool
}
