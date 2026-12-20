package provider

import (
	"fmt"
	"strings"

	forgepull "github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
)

type gitlab struct {
	cli *run.cliRunner
}

func NewGitLab(cli *run.cliRunner) *gitlab {
	return &gitlab{cli: cli}
}

func (g *gitlab) ProtectedBranches(cwd string) (
	branches []string,
	err error,
) {
	out, err := g.cli.Run(run.NewCall(
		run.ToolGlab, cwd,
		"api", "projects/:id/protected_branches",
		"--jq", ".[].name",
	))
	if err != nil {
		return nil, fmt.Errorf("gitlab: protected-branches: %w", err)
	}
	return parseLines(out), nil
}

func (g *gitlab) OwnerAvatarURL(cwd string) (
	url string,
	err error,
) {
	out, err := g.cli.Run(run.NewCall(run.ToolGlab, cwd, "api", "projects/:id", "--jq", ".namespace.avatar_url"))
	if err != nil {
		return "", fmt.Errorf("gitlab: owner-avatar: %w", err)
	}
	return strings.TrimSpace(out), nil
}

func (g *gitlab) PullRequestForBranch(
	cwd string,
	branch string,
) (
	info *forgepull.PRInfo,
	err error,
) {
	out, err := g.cli.Run(run.NewCall(
		run.ToolGlab, cwd,
		"mr", "list",
		"--source-branch", branch,
		"--state", "all",
		"--output", "json",
	))
	if err != nil {
		return nil, fmt.Errorf("gitlab: list-mrs: %w", err)
	}
	pulls, err := gitlabPulls(out)
	if err != nil {
		return nil, fmt.Errorf("gitlab: list-mrs: parse: %w", err)
	}
	return g.cli.BranchPull(cwd, branch, pulls)
}

func (g *gitlab) OpenPullRequests(cwd string) (
	open []forgepull.PRLink,
	err error,
) {
	out, err := g.cli.Run(run.NewCall(
		run.ToolGlab, cwd,
		"mr", "list",
		"--state", "opened",
		"--output", "json",
	))
	if err != nil {
		return nil, fmt.Errorf("gitlab: open-mrs: %w", err)
	}
	pulls, err := gitlabPulls(out)
	if err != nil {
		return nil, fmt.Errorf("gitlab: open-mrs: parse: %w", err)
	}
	return run.Links(pulls), nil
}

func gitlabPulls(data string) (
	pulls []forgepull.Pull,
	err error,
) {
	raw, err := Decode[[]gitlabPull](data)
	if err != nil {
		return nil, err
	}
	for _, item := range raw {
		pulls = append(pulls, forgepull.Pull{
			Number: item.IID,
			Status: gitlabStatus(item.State),
			URL:    item.WebURL,
			Title:  item.Title,
			Head:   item.SourceBranch,
			Base:   item.TargetBranch,
			Sha:    item.SHA,
		})
	}
	return pulls, nil
}

func gitlabStatus(state string) string {
	switch strings.ToLower(state) {
	case "opened":
		return forgepull.StatusOpen
	case "merged":
		return forgepull.StatusMerged
	default:
		return forgepull.StatusClosed
	}
}
