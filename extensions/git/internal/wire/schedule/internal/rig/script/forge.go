package script

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

type Forge struct {
	Pulls map[string]*schedule.PullRequest
	Err   error
}

func (f *Forge) PollOnView(
	_ string,
	branch string,
) (
	pull *schedule.PullRequest,
	err error,
) {
	return f.Pulls[branch], f.Err
}
