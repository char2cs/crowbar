package worktree

import (
	"slices"
	"strings"
)

func (s *Service) RemoteBranches(
	repo string,
	protected []string,
	imported []string,
) (
	branches []RemoteBranch,
	err error,
) {
	_, fetchErr := s.require("fetch prune", repo, TimeoutFetchPrune, "fetch", "--prune", "origin")
	s.warn("could not refresh origin; listing cached remote-tracking refs", fetchErr)
	result, err := s.require("list remote branches", repo, 0, "branch", "-r", "--format=%(refname:short)")
	if err != nil {
		return nil, err
	}
	for _, name := range originNames(result.Stdout) {
		branches = append(branches, RemoteBranch{
			Name:      name,
			Protected: slices.Contains(protected, name),
			Imported:  slices.Contains(imported, name),
		})
	}
	slices.SortStableFunc(branches, protectedFirst)
	return branches, nil
}

func originNames(output string) (names []string) {
	for line := range strings.SplitSeq(output, "\n") {
		name, found := strings.CutPrefix(strings.TrimSpace(line), originPrefix)
		fresh := name != "" && !slices.Contains(names, name)
		if found && fresh {
			names = append(names, name)
		}
	}
	return names
}

func protectedFirst(
	first RemoteBranch,
	second RemoteBranch,
) int {
	switch {
	case first.Protected == second.Protected:
		return 0
	case first.Protected:
		return -1
	}
	return 1
}
