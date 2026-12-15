package repoimport

import "strings"

type repos struct {
	git       Runner
	worktrees Lister
}

func (r repos) TopLevel(dir string) (
	top string,
	found bool,
	err error,
) {
	result, err := r.git.Run(dir, "rev-parse", "--show-toplevel")
	if err != nil || result.ExitCode != 0 {
		return "", false, err
	}
	return strings.TrimSpace(result.Stdout), true, nil
}

func (r repos) Verify(
	repo string,
	rev string,
) bool {
	result, err := r.git.Run(repo, "rev-parse", "--verify", "--quiet", rev)
	return err == nil && result.ExitCode == 0
}

func (r repos) HeadRef(repo string) (
	ref string,
	found bool,
) {
	entries, err := r.worktrees.List(repo)
	if err != nil || len(entries) == 0 {
		return "", false
	}
	return entries[0].Branch, entries[0].Branch != ""
}
