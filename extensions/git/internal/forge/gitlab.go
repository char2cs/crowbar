package forge

import (
	"fmt"
	"strings"
)

type gitlab struct {
	cli *cliRunner
}

func newGitLab(cli *cliRunner) *gitlab {
	return &gitlab{cli: cli}
}

func (g *gitlab) ProtectedBranches(cwd string) (
	branches []string,
	err error,
) {
	out, err := g.cli.run(newCall(
		toolGlab, cwd,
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
	out, err := g.cli.run(newCall(toolGlab, cwd, "api", "projects/:id", "--jq", ".namespace.avatar_url"))
	if err != nil {
		return "", fmt.Errorf("gitlab: owner-avatar: %w", err)
	}
	return strings.TrimSpace(out), nil
}

func (g *gitlab) PullRequestForBranch(
	cwd string,
	branch string,
) (
	info *PRInfo,
	err error,
) {
	out, err := g.cli.run(newCall(
		toolGlab, cwd,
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
	return g.cli.branchPull(cwd, branch, pulls)
}

func (g *gitlab) OpenPullRequests(cwd string) (
	open []PRLink,
	err error,
) {
	out, err := g.cli.run(newCall(
		toolGlab, cwd,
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
	return links(pulls), nil
}

func gitlabPulls(data string) (
	pulls []pull,
	err error,
) {
	raw, err := decode[[]gitlabPull](data)
	if err != nil {
		return nil, err
	}
	for _, item := range raw {
		pulls = append(pulls, pull{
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
		return statusOpen
	case "merged":
		return statusMerged
	default:
		return statusClosed
	}
}
