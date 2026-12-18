package worktree

import (
	"slices"
	"strings"
)

const refMissingExitCode = 1

func (s *Service) HasLocalBranch(
	repo string,
	branch string,
) (
	exists bool,
	err error,
) {
	return s.refExists("local branch exists", repo, localRefPrefix+branch)
}

func (s *Service) HasTrackingBranch(
	repo string,
	branch string,
) (
	exists bool,
	err error,
) {
	return s.refExists("remote tracking branch exists", repo, trackingRefPrefix+branch)
}

func (s *Service) HasRemoteBranch(
	repo string,
	branch string,
) bool {
	result, err := s.require("remote branch exists", repo, TimeoutRemoteCheck, "ls-remote", "--heads", "origin", branch)
	return err == nil && strings.TrimSpace(result.Stdout) != ""
}

func (s *Service) OnRemote(
	repo string,
	branch string,
) (
	onRemote bool,
	err error,
) {
	tracking, err := s.HasTrackingBranch(repo, branch)
	if err != nil {
		return false, err
	}
	return tracking || s.HasRemoteBranch(repo, branch), nil
}

func (s *Service) refExists(
	op string,
	repo string,
	ref string,
) (
	exists bool,
	err error,
) {
	result, err := s.run(op, repo, 0, "show-ref", "--verify", "--quiet", ref)
	if err != nil {
		return false, err
	}
	if result.ExitCode == refMissingExitCode {
		return false, nil
	}
	return result.ExitCode == 0, requireSuccess(op, result)
}

const (
	worktreeLinePrefix = "worktree "
	headLinePrefix     = "HEAD "
	branchLinePrefix   = "branch refs/heads/"
	prunableLine       = "prunable"
)

func (s *Service) List(repo string) (
	entries []Entry,
	err error,
) {
	result, err := s.require("worktree list", repo, 0, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	return parseList(result.Stdout), nil
}

func parseList(output string) (entries []Entry) {
	var current Entry
	for line := range strings.SplitSeq(strings.TrimSpace(output), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			current = applyLine(current, line)
			continue
		}
		entries = appendEntry(entries, current)
		current = Entry{}
	}
	return appendEntry(entries, current)
}

func appendEntry(
	entries []Entry,
	entry Entry,
) []Entry {
	if entry.Path == "" {
		return entries
	}
	return append(entries, entry)
}

func applyLine(
	entry Entry,
	line string,
) Entry {
	if path, found := strings.CutPrefix(line, worktreeLinePrefix); found {
		entry.Path = path
		return entry
	}
	if head, found := strings.CutPrefix(line, headLinePrefix); found {
		entry.Head = head
		return entry
	}
	if branch, found := strings.CutPrefix(line, branchLinePrefix); found {
		entry.Branch = branch
		return entry
	}
	if line == prunableLine || strings.HasPrefix(line, prunableLine+" ") {
		entry.Prunable = true
	}
	return entry
}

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
