package forge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/forge"
	pr "github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
)

type scheduleView struct {
	forge *forge.Forge
}

func (v scheduleView) PollOnView(
	cwd string,
	branch string,
) (
	pull *pr.PullRequest,
	err error,
) {
	state, err := v.forge.PollOnView(cwd, branch)
	if err != nil {
		return nil, err
	}
	if state.PR == nil {
		return nil, nil
	}
	return &pr.PullRequest{Status: state.PR.Status, Base: state.PR.TargetBranch}, nil
}
