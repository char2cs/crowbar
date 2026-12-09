package worktree

import "time"

const (
	TimeoutFetch       = 3 * time.Minute
	TimeoutFetchPrune  = 45 * time.Second
	TimeoutRemoteCheck = 30 * time.Second
)
