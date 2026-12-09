package worktree

import (
	"errors"
	"fmt"
	"strings"
)

func (s *Service) AddTracking(
	repo string,
	path string,
	branch string,
) (
	added Added,
	err error,
) {
	if err = s.refreshBranch(repo, branch); err != nil {
		return Added{}, err
	}
	localTip, err := s.localTip(repo, branch)
	if err != nil {
		return Added{}, err
	}
	remoteRef := originPrefix + branch
	forkPoint, err := s.revParse(repo, remoteRef)
	if err != nil {
		return Added{}, fmt.Errorf("worktree: add tracking: resolve origin: %w", err)
	}
	err = s.addRetrying(
		"worktree add tracking", repo, branch,
		"worktree", "add", "--track", "-B", branch, path, remoteRef,
	)
	if err != nil {
		return Added{}, err
	}
	s.warnDiscardedTip(repo, branch, localTip, forkPoint)
	return Added{StartSha: forkPoint, CreatedBranch: localTip == ""}, nil
}

func (s *Service) fetchBranch(
	repo string,
	branch string,
) error {
	_, err := s.require("fetch ref", repo, TimeoutFetch, "fetch", "origin", branch)
	return err
}

func (s *Service) refreshBranch(
	repo string,
	branch string,
) error {
	fetchErr := s.fetchBranch(repo, branch)
	if fetchErr == nil {
		return nil
	}
	tracking, err := s.HasTrackingBranch(repo, branch)
	if err != nil || !tracking {
		return fmt.Errorf("worktree: fetch origin branch: %w", fetchErr)
	}
	s.warn("could not fetch origin branch; using the local remote-tracking ref", fetchErr)
	return nil
}

func (s *Service) localTip(
	repo string,
	branch string,
) (
	tip string,
	err error,
) {
	tip, err = s.revParse(repo, localRefPrefix+branch)
	var notFound *BranchNotFoundError
	if errors.As(err, &notFound) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("worktree: read local tip of %q: %w", branch, err)
	}
	return tip, nil
}

func (s *Service) addRetrying(
	op string,
	repo string,
	branch string,
	args ...string,
) error {
	_, err := s.require(op, repo, 0, args...)
	var gitErr *GitError
	if errors.As(err, &gitErr) && gitErr.isStaleConflict() {
		s.warn("stale worktree registrations not pruned", s.Prune(repo))
		_, err = s.require(op, repo, 0, args...)
	}
	if err == nil {
		return nil
	}
	return classifyTaken(branch, err)
}

func (s *Service) warnDiscardedTip(
	repo string,
	branch string,
	localTip string,
	originTip string,
) {
	if localTip == "" || localTip == originTip {
		return
	}
	result, err := s.require("merge-base", repo, 0, "merge-base", localTip, originTip)
	if err == nil && strings.TrimSpace(result.Stdout) == localTip {
		return
	}
	s.logger.Warn(
		"worktree: local branch " + branch + " had diverged from origin and was reset to origin's tip; old tip " +
			localTip + " is recoverable via reflog",
	)
}
