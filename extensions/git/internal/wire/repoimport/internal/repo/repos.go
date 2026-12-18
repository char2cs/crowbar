package repo

import "strings"

type Repos struct {
	Git       Runner
	Worktrees Lister
}

func (r Repos) TopLevel(dir string) (
	top string,
	found bool,
	err error,
) {
	result, err := r.Git.Run(dir, "rev-parse", "--show-toplevel")
	if err != nil || result.ExitCode != 0 {
		return "", false, err
	}
	return strings.TrimSpace(result.Stdout), true, nil
}

func (r Repos) Verify(
	repo string,
	rev string,
) bool {
	result, err := r.Git.Run(repo, "rev-parse", "--verify", "--quiet", rev)
	return err == nil && result.ExitCode == 0
}

func (r Repos) HeadRef(repo string) (
	ref string,
	found bool,
) {
	entries, err := r.Worktrees.List(repo)
	if err != nil || len(entries) == 0 {
		return "", false
	}
	return entries[0].Branch, entries[0].Branch != ""
}
