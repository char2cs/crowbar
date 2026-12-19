package audit

type RiskRequest struct {
	Repo       string
	Worktree   string
	Removal    Removal
	DropBranch string
}
