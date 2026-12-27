package repo

type Worktree struct {
	Path     string
	Branch   string
	Head     string
	Prunable bool
	Locked   bool
}
