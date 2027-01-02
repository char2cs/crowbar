package worktree

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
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
	result, err := s.require("remote branch exists", repo, port.TimeoutRemoteCheck, "ls-remote", "--heads", "origin", branch)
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

func (s *Service) CaseTwin(
	repo string,
	branch string,
) (
	twin string,
	err error,
) {
	for _, prefix := range []string{localRefPrefix, trackingRefPrefix} {
		names, err := s.branchNames(repo, prefix)
		if err != nil {
			return "", err
		}
		if slices.Contains(names, branch) {
			return "", nil
		}
		index := slices.IndexFunc(names, func(name string) bool { return strings.EqualFold(name, branch) })
		if index >= 0 {
			return names[index], nil
		}
	}
	return "", nil
}

func (s *Service) branchNames(
	repo string,
	prefix string,
) (
	names []string,
	err error,
) {
	result, err := s.require("list branch names", repo, 0, "for-each-ref", "--format=%(refname)", prefix)
	if err != nil {
		return nil, err
	}
	for line := range strings.SplitSeq(result.Stdout, "\n") {
		if name, found := strings.CutPrefix(strings.TrimSpace(line), prefix); found {
			names = append(names, name)
		}
	}
	return names, nil
}

func (s *Service) requireDistinct(
	repo string,
	branch string,
) error {
	twin, err := s.CaseTwin(repo, branch)
	if err != nil {
		return fmt.Errorf("worktree: branch names: %w", err)
	}
	if twin == "" {
		return nil
	}
	return &fault.BranchExistsError{Branch: branch, Cause: fmt.Errorf("%q differs only in case", twin)}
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
	return result.ExitCode == 0, fault.RequireSuccess(op, result)
}

const (
	worktreeLinePrefix = "worktree "
	headLinePrefix     = "HEAD "
	branchLinePrefix   = "branch refs/heads/"
	prunableLine       = "prunable"
	lockedLine         = "locked"
	bareLine           = "bare"
)

func (s *Service) List(repo string) (
	entries []checkout.Entry,
	err error,
) {
	result, err := s.require("worktree list", repo, 0, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	return s.asStored(repo, parseList(result.Stdout)), nil
}

func parseList(output string) (entries []checkout.Entry) {
	var current checkout.Entry
	for line := range strings.SplitSeq(strings.TrimSpace(output), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			current = applyLine(current, line)
			continue
		}
		entries = appendEntry(entries, current)
		current = checkout.Entry{}
	}
	return appendEntry(entries, current)
}

func appendEntry(
	entries []checkout.Entry,
	entry checkout.Entry,
) []checkout.Entry {
	if entry.Path == "" {
		return entries
	}
	return append(entries, entry)
}

func applyLine(
	entry checkout.Entry,
	line string,
) checkout.Entry {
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
	label, _, _ := strings.Cut(line, " ")
	entry.Prunable = entry.Prunable || label == prunableLine
	entry.Locked = entry.Locked || label == lockedLine
	entry.Bare = entry.Bare || label == bareLine
	return entry
}

func (s *Service) RemoteBranches(
	repo string,
	protected []string,
	imported []string,
) (
	branches []checkout.RemoteBranch,
	err error,
) {
	_, fetchErr := s.require("fetch prune", repo, port.TimeoutFetchPrune, "fetch", "--prune", "origin")
	s.warn("could not refresh origin; listing cached remote-tracking refs", fetchErr)
	result, err := s.require("list remote branches", repo, 0, "branch", "-r", "--format=%(refname:short)")
	if err != nil {
		return nil, err
	}
	for _, name := range originNames(result.Stdout) {
		branches = append(branches, checkout.RemoteBranch{
			Name:      name,
			Protected: slices.Contains(protected, name),
			Imported:  slices.Contains(imported, name),
		})
	}
	if fetchErr != nil && len(branches) == 0 {
		return nil, s.whyNoBranches(repo, fetchErr)
	}
	slices.SortStableFunc(branches, protectedFirst)
	return branches, nil
}

func (s *Service) whyNoBranches(
	repo string,
	fetchErr error,
) error {
	if _, err := s.require("find origin", repo, 0, "remote", "get-url", "origin"); err != nil {
		return fault.ErrNoRemote
	}
	return fetchErr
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
	first checkout.RemoteBranch,
	second checkout.RemoteBranch,
) int {
	switch {
	case first.Protected == second.Protected:
		return 0
	case first.Protected:
		return -1
	}
	return 1
}
