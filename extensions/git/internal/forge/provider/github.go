package provider

import (
	"fmt"
	"strings"

	forgepull "github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
)

const githubOpenLimit = "500"

type github struct {
	cli    *run.cliRunner
	remote string
}

func NewGitHub(
	cli *run.cliRunner,
	remote string,
) *github {
	return &github{cli: cli, remote: remote}
}

func (g *github) ProtectedBranches(cwd string) (
	branches []string,
	err error,
) {
	slug, err := forgepull.SlugFromURL(g.remote)
	if err != nil {
		return nil, fmt.Errorf("github: protected-branches: %w", err)
	}
	out, err := g.cli.Run(run.NewCall(
		run.ToolGH, cwd,
		"api", "repos/"+slug+"/branches",
		"--paginate",
		"--jq", ".[] | select(.protected) | .name",
	))
	if err != nil {
		return nil, fmt.Errorf("github: protected-branches: %w", err)
	}
	return parseLines(out), nil
}

func (g *github) OwnerAvatarURL(cwd string) (
	url string,
	err error,
) {
	slug, err := forgepull.SlugFromURL(g.remote)
	if err != nil {
		return "", fmt.Errorf("github: owner-avatar: %w", err)
	}
	out, err := g.cli.Run(run.NewCall(run.ToolGH, cwd, "api", "repos/"+slug, "--jq", ".owner.avatar_url"))
	if err != nil {
		return "", fmt.Errorf("github: owner-avatar: %w", err)
	}
	return strings.TrimSpace(out), nil
}

func (g *github) PullRequestForBranch(
	cwd string,
	branch string,
) (
	info *forgepull.PRInfo,
	err error,
) {
	out, err := g.cli.Run(run.NewCall(
		run.ToolGH, cwd,
		"pr", "list",
		"--head", branch,
		"--json", "number,state,url,title,baseRefName,headRefOid",
		"--state", "all",
	))
	if err != nil {
		return nil, fmt.Errorf("github: list-prs: %w", err)
	}
	pulls, err := githubPulls(out)
	if err != nil {
		return nil, fmt.Errorf("github: list-prs: parse: %w", err)
	}
	return g.cli.BranchPull(cwd, branch, pulls)
}

func (g *github) OpenPullRequests(cwd string) (
	open []forgepull.PRLink,
	err error,
) {
	out, err := g.cli.Run(run.NewCall(
		run.ToolGH, cwd,
		"pr", "list",
		"--state", "open",
		"--limit", githubOpenLimit,
		"--json", "number,state,url,title,headRefName,baseRefName",
	))
	if err != nil {
		return nil, fmt.Errorf("github: open-prs: %w", err)
	}
	pulls, err := githubPulls(out)
	if err != nil {
		return nil, fmt.Errorf("github: open-prs: parse: %w", err)
	}
	return run.Links(pulls), nil
}

func githubPulls(data string) (
	pulls []forgepull.Pull,
	err error,
) {
	raw, err := Decode[[]githubPull](data)
	if err != nil {
		return nil, err
	}
	for _, item := range raw {
		pulls = append(pulls, forgepull.Pull{
			Number: item.Number,
			Status: githubStatus(item.State),
			URL:    item.URL,
			Title:  item.Title,
			Head:   item.HeadRefName,
			Base:   item.BaseRefName,
			Sha:    item.HeadRefOid,
		})
	}
	return pulls, nil
}

func githubStatus(state string) string {
	switch strings.ToUpper(state) {
	case "OPEN":
		return forgepull.StatusOpen
	case "MERGED":
		return forgepull.StatusMerged
	default:
		return forgepull.StatusClosed
	}
}
