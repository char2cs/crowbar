package drift

type Indexes interface {
	Written(worktree string) (at uint64)
}
