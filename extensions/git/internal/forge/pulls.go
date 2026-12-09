package forge

func bestPull(pulls []pull) (
	best pull,
	found bool,
) {
	for _, candidate := range pulls {
		if !found || candidate.outranks(best) {
			best, found = candidate, true
		}
	}
	return best, found
}

func (c *cliRunner) branchPull(
	cwd string,
	branch string,
	pulls []pull,
) (
	info *PRInfo,
	err error,
) {
	best, found := bestPull(pulls)
	if !found || !c.owns(cwd, branch, best) {
		return nil, nil
	}
	chosen := best.info()
	return &chosen, nil
}

func (c *cliRunner) owns(
	cwd string,
	branch string,
	p pull,
) bool {
	if p.Status == statusOpen || p.Sha == "" {
		return true
	}
	_, err := c.run(newCall(toolGit, cwd, "merge-base", "--is-ancestor", p.Sha, branch))
	return err == nil
}

func links(pulls []pull) (out []PRLink) {
	out = make([]PRLink, 0, len(pulls))
	for _, p := range pulls {
		out = append(out, p.link())
	}
	return out
}
