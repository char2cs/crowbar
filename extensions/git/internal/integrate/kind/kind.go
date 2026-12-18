package kind

type Kind string

const (
	Repo        Kind = "repo"
	Worktree    Kind = "worktree"
	Placeholder Kind = "placeholder"
	User        Kind = "user"
)
