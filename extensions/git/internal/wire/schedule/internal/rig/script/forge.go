package script

import (
	pr "github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
)

type Forge struct {
	Pulls map[string]*pr.PullRequest
	Err   error
}

func (f *Forge) PollOnView(
	_ string,
	branch string,
) (
	pull *pr.PullRequest,
	err error,
) {
	return f.Pulls[branch], f.Err
}
