package killwrite

type Scenario struct {
	Space     string
	Repo      string
	Worktree  string
	Thread    string
	Source    string
	Target    string
	Threads   int
	Worktrees int
}
