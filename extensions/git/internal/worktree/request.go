package worktree

import "time"

type Request struct {
	Cwd     string
	Args    []string
	Timeout time.Duration
}
