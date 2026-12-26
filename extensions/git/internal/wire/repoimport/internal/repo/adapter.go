package repo

import "strings"

type Adapter struct {
	Git       Runner
	Worktrees Lister
}

func (r Adapter) TopLevel(dir string) (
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

func (r Adapter) Spelled(
	repo string,
	root string,
	path string,
) (
	spelled string,
	err error,
) {
	return r.Worktrees.Spelled(repo, root, path)
}

func (r Adapter) Bare(dir string) bool {
	result, err := r.Git.Run(dir, "rev-parse", "--is-bare-repository")
	return err == nil && strings.TrimSpace(result.Stdout) == "true"
}

func (r Adapter) Verify(
	repo string,
	rev string,
) bool {
	result, err := r.Git.Run(repo, "rev-parse", "--verify", "--quiet", rev)
	return err == nil && result.ExitCode == 0
}

func (r Adapter) HeadRef(repo string) (
	ref string,
	found bool,
) {
	entries, err := r.Worktrees.List(repo)
	if err != nil || len(entries) == 0 {
		return "", false
	}
	return entries[0].Branch, entries[0].Branch != ""
}
