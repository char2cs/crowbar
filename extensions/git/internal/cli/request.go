package cli

import "time"

type Request struct {
	Template string
	Cwd      string
	Args     []string
	Stdin    []byte
	Timeout  time.Duration
}

const (
	TemplateGit  = "git"
	TemplateGh   = "gh"
	TemplateGlab = "glab"
)

const (
	TimeoutLocal       = 60 * time.Second
	TimeoutFetch       = 3 * time.Minute
	TimeoutFetchPrune  = 45 * time.Second
	TimeoutRemoteCheck = 30 * time.Second
)
