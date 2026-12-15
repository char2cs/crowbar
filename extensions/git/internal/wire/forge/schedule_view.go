package forge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/forge"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

type scheduleView struct {
	forge *forge.Forge
}

func (v scheduleView) PollOnView(
	cwd string,
	branch string,
) (
	pull *schedule.PullRequest,
	err error,
) {
	state, err := v.forge.PollOnView(cwd, branch)
	if err != nil {
		return nil, err
	}
	if state.PR == nil {
		return nil, nil
	}
	return &schedule.PullRequest{Status: state.PR.Status, Base: state.PR.TargetBranch}, nil
}
