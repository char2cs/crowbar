package run

import (
	"time"
)

type Call struct {
	Tool    string
	Cwd     string
	Args    []string
	Stdin   []byte
	Timeout time.Duration
}

const (
	ToolGit  = "git"
	ToolGH   = "gh"
	ToolGlab = "glab"
)
