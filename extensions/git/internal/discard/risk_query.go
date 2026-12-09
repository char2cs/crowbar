package discard

type RiskQuery struct {
	Repo       string
	Worktree   string
	Forced     bool
	DropBranch string
}
