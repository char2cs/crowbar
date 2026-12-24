package worktree

import (
	"errors"
	"fmt"
	"strings"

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
	_, err = s.require("worktree add branch", repo, 0, "worktree", "add", path, "-b", branch, sha)
	if err != nil {
		return checkout.Added{}, classifyTaken(branch, err)
	}
	return checkout.Added{StartSha: sha, CreatedBranch: true}, nil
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
	followsOrigin := err == nil && onOrigin
	if followsOrigin && !s.hasOwnCommits(repo, branch) {
		return s.AddTracking(repo, path, branch)
	}
	if err = s.addRetrying("worktree add", repo, branch, "worktree", "add", path, branch); err != nil {
		return checkout.Added{}, fmt.Errorf("worktree: add %q: %w", branch, err)
	}
	tip, err := s.revParse(repo, localRefPrefix+branch)
	s.warn("could not resolve the branch tip; the fork point stays empty", err)
	return checkout.Added{StartSha: tip}, nil
}

func (s *Service) hasOwnCommits(
	repo string,
	branch string,
) bool {
	tip, err := s.localTip(repo, branch)
	if err == nil && tip == "" {
		return false
	}
	result, err := s.require("rev-list", repo, 0, "rev-list", "--count", originPrefix+branch+".."+localRefPrefix+branch)
	return err != nil || strings.TrimSpace(result.Stdout) != "0"
}

func (s *Service) AddTracking(
	repo string,
	path string,
	branch string,
) (
	added checkout.Added,
	err error,
) {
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
	err = s.addRetrying(
		"worktree add tracking", repo, branch,
		"worktree", "add", "--track", "-B", branch, path, remoteRef,
	)
	if err != nil {
		return checkout.Added{}, err
	}
	s.warnDiscardedTip(repo, branch, localTip, forkPoint)
	return checkout.Added{StartSha: forkPoint, CreatedBranch: localTip == ""}, nil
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
