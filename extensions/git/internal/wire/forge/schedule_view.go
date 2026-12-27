package forge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/forge"
	pr "github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
)

type scheduleView struct {
	forge forge.Forge
}

func (v scheduleView) PollOnView(
	cwd string,
	branch string,
) (
	answer pr.Answer,
	err error,
) {
	state, err := v.forge.PollOnView(cwd, branch)
	if err != nil {
		return pr.Answer{}, err
	}
	answer = pr.Answer{Protected: state.Protected, Answered: state.Answered}
	if state.PR != nil {
		answer.Pull = &pr.PullRequest{Head: branch, Status: state.PR.Status, Base: state.PR.TargetBranch}
	}
	return answer, nil
}

func (v scheduleView) Survey(cwd string) (
	survey pr.Survey,
	err error,
) {
	found, err := v.forge.Survey(cwd)
	if err != nil {
		return pr.Survey{}, err
	}
	survey = pr.Survey{Protected: found.Protected, Answered: found.Answered}
	for _, open := range found.Open {
		survey.Open = append(survey.Open, pr.PullRequest{Head: open.Head, Base: open.Base, Status: open.Status})
	}
	return survey, nil
}
