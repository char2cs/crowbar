package worktree

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
)

func (s *Service) AddBranch(
	repo string,
	path string,
	branch string,
	start string,
) (
	added checkout.Added,
	err error,
) {
	sha, err := s.revParse(repo, start)
	if err != nil {
		return checkout.Added{}, fmt.Errorf("worktree: add branch: resolve start: %w", err)
	}
	if err = s.requireDistinct(repo, branch); err != nil {
		return checkout.Added{}, err
	}
	_, err = s.require("worktree add branch", repo, 0, "worktree", "add", path, "-b", branch, sha)
	if err != nil {
		return checkout.Added{}, classifyTaken(branch, err)
	}
	return checkout.Added{StartSha: sha, CreatedBranch: true}, nil
}

func (s *Service) AddDetached(
	repo string,
	path string,
	commit string,
) error {
	_, err := s.require("worktree add detached", repo, 0, "worktree", "add", "--detach", path, commit)
	return err
}

func classifyTaken(
	branch string,
	err error,
) error {
	var gitErr *fault.GitError
	if errors.As(err, &gitErr) && gitErr.IsBranchTaken() {
		return &fault.BranchExistsError{Branch: branch, Cause: err}
	}
	return err
}

func (s *Service) AddExisting(
	repo string,
	path string,
	branch string,
) (
	added checkout.Added,
	err error,
) {
	onOrigin, err := s.HasTrackingBranch(repo, branch)
	if err == nil && onOrigin {
		return s.AddTracking(repo, path, branch)
	}
	if err = s.requireDistinct(repo, branch); err != nil {
		return checkout.Added{}, err
	}
	if err = s.addRetrying("worktree add", repo, branch, "worktree", "add", path, branch); err != nil {
		return checkout.Added{}, fmt.Errorf("worktree: add %q: %w", branch, err)
	}
	tip, err := s.revParse(repo, localRefPrefix+branch)
	s.warn("could not resolve the branch tip; the fork point stays empty", err)
	return checkout.Added{StartSha: tip}, nil
}

const keptDiverged = "worktree: keeping %s as it is: %d commit(s) origin lacks, %d commit(s) of origin it lacks"

func (s *Service) AddTracking(
	repo string,
	path string,
	branch string,
) (
	added checkout.Added,
	err error,
) {
	if err = s.requireDistinct(repo, branch); err != nil {
		return checkout.Added{}, err
	}
	if err = s.refreshBranch(repo, branch); err != nil {
		return checkout.Added{}, err
	}
	localTip, err := s.localTip(repo, branch)
	if err != nil {
		return checkout.Added{}, err
	}
	remoteRef := originPrefix + branch
	forkPoint, err := s.revParse(repo, remoteRef)
	if err != nil {
		return checkout.Added{}, fmt.Errorf("worktree: add tracking: resolve origin: %w", err)
	}
	if s.hasOwnCommits(repo, branch, localTip) {
		return s.addKeeping(repo, path, branch, localTip)
	}
	err = s.addRetrying(
		"worktree add tracking", repo, branch,
		"worktree", "add", "--track", "-B", branch, path, remoteRef,
	)
	if err != nil {
		return checkout.Added{}, err
	}
	return checkout.Added{StartSha: forkPoint, CreatedBranch: localTip == ""}, nil
}

func (s *Service) hasOwnCommits(
	repo string,
	branch string,
	localTip string,
) bool {
	if localTip == "" {
		return false
	}
	behind, ahead, err := s.divergence(repo, branch)
	if err != nil {
		s.warn("could not compare "+branch+" with origin; keeping it", err)
		return true
	}
	if ahead == 0 {
		return false
	}
	if behind > 0 {
		s.logger.Warn(fmt.Sprintf(keptDiverged, branch, ahead, behind))
	}
	return true
}

func (s *Service) divergence(
	repo string,
	branch string,
) (
	behind int,
	ahead int,
	err error,
) {
	span := originPrefix + branch + "..." + localRefPrefix + branch
	result, err := s.require("rev-list", repo, 0, "rev-list", "--left-right", "--count", span)
	if err != nil {
		return 0, 0, err
	}
	if _, err = fmt.Sscan(result.Stdout, &behind, &ahead); err != nil {
		return 0, 0, fmt.Errorf("rev-list: unreadable counts %q: %w", result.Stdout, err)
	}
	return behind, ahead, nil
}

func (s *Service) addKeeping(
	repo string,
	path string,
	branch string,
	localTip string,
) (
	added checkout.Added,
	err error,
) {
	if err = s.addRetrying("worktree add", repo, branch, "worktree", "add", path, branch); err != nil {
		return checkout.Added{}, err
	}
	_, err = s.require("set upstream", repo, 0, "branch", "--set-upstream-to="+originPrefix+branch, branch)
	s.warn("could not set the upstream of the kept branch", err)
	return checkout.Added{StartSha: localTip}, nil
}

func (s *Service) fetchBranch(
	repo string,
	branch string,
) error {
	_, err := s.require("fetch ref", repo, port.TimeoutFetch, "fetch", "origin", branch)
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
	var notFound *fault.BranchNotFoundError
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
	var gitErr *fault.GitError
	if errors.As(err, &gitErr) && gitErr.IsStaleConflict() {
		s.warn("stale worktree registrations not pruned", s.Prune(repo))
		_, err = s.require(op, repo, 0, args...)
	}
	if err == nil {
		return nil
	}
	return classifyTaken(branch, err)
}

func (s *Service) Create(
	repo string,
	path string,
	branch string,
	parent checkout.Parent,
) (
	added checkout.Added,
	err error,
) {
	onRemote, err := s.OnRemote(repo, branch)
	if err != nil {
		return checkout.Added{}, fmt.Errorf("worktree: create: %w", err)
	}
	if onRemote {
		return s.createTracking(repo, path, branch)
	}
	return s.createBranch(repo, path, branch, parent)
}

func (s *Service) createTracking(
	repo string,
	path string,
	branch string,
) (
	added checkout.Added,
	err error,
) {
	added, err = s.AddTracking(repo, path, branch)
	if err == nil || !s.freeHome(repo, branch) {
		return added, err
	}
	added, err = s.AddTracking(repo, path, branch)
	return s.markDetached(repo, branch, added, err)
}

func (s *Service) createBranch(
	repo string,
	path string,
	branch string,
	parent checkout.Parent,
) (
	added checkout.Added,
	err error,
) {
	added, err = s.AddBranch(repo, path, branch, s.ParentStart(repo, parent))
	if err == nil || !s.freeHome(repo, branch) {
		return added, err
	}
	added, err = s.AddBranch(repo, path, branch, s.ParentStart(repo, parent))
	return s.markDetached(repo, branch, added, err)
}

func (s *Service) freeHome(
	repo string,
	branch string,
) bool {
	holder, err := s.ResolveHolder(repo, branch)
	if err != nil || holder.Kind != checkout.HeldByHome {
		return false
	}
	return s.Detach(repo) == nil
}

func (s *Service) markDetached(
	repo string,
	branch string,
	added checkout.Added,
	err error,
) (
	result checkout.Added,
	resultErr error,
) {
	if err != nil {
		s.warn("re-attach main worktree after rollback", s.Switch(repo, branch))
		return checkout.Added{}, err
	}
	added.Detached = true
	return added, nil
}
