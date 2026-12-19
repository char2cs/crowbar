package run

import (
	forgepull "github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
)

func bestPull(pulls []forgepull.Pull) (
	best forgepull.Pull,
	found bool,
) {
	for _, candidate := range pulls {
		if !found || candidate.Outranks(best) {
			best, found = candidate, true
		}
	}
	return best, found
}

func (c *CliRunner) BranchPull(
	cwd string,
	branch string,
	pulls []forgepull.Pull,
) (
	info *forgepull.PRInfo,
	err error,
) {
	best, found := bestPull(pulls)
	if !found || !c.owns(cwd, branch, best) {
		return nil, nil
	}
	chosen := best.Info()
	return &chosen, nil
}

func (c *CliRunner) owns(
	cwd string,
	branch string,
	p forgepull.Pull,
) bool {
	if p.Status == forgepull.StatusOpen || p.Sha == "" {
		return true
	}
	_, err := c.Run(NewCall(ToolGit, cwd, "merge-base", "--is-ancestor", p.Sha, branch))
	return err == nil
}

func Links(pulls []forgepull.Pull) (out []forgepull.PRLink) {
	out = make([]forgepull.PRLink, 0, len(pulls))
	for _, p := range pulls {
		out = append(out, p.Link())
	}
	return out
}
