package worktree

import (
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/fault"
)

const forceFlag = "--force"

func (s *Service) Remove(
	repo string,
	path string,
) {
	s.warn("worktree remove failed (continuing)", s.remove(repo, path))
}

func (s *Service) ForceRemove(
	repo string,
	path string,
) error {
	return s.remove(repo, path, forceFlag)
}

func (s *Service) remove(
	repo string,
	path string,
	flags ...string,
) error {
	if samePath(path, repo) || !s.owns(path) {
		s.logger.Warn("worktree: not a worktree Crowbar created; leaving it in place: " + path)
		return nil
	}
	if !s.stillStands(repo, path) {
		return nil
	}
	args := append([]string{"worktree", "remove"}, flags...)
	_, err := s.require("worktree remove", repo, 0, append(args, path)...)
	var gitErr *fault.GitError
	if errors.As(err, &gitErr) && gitErr.IsNotWorktree() {
		s.reportLeftBehind(path)
		return nil
	}
	if problem.IsMissing(err) {
		s.warn("the repository is gone; its worktree stays on disk: "+path, err)
		return nil
	}
	return err
}

func (s *Service) stillStands(
	repo string,
	path string,
) bool {
	linked, err := s.paths.Linked(path)
	if err != nil {
		s.leaveUnknown(repo, path, err)
		return false
	}
	if linked {
		s.logger.Warn("worktree: a link stands where the worktree was; leaving it and what it points at: " + path)
	}
	return !linked
}

func (s *Service) leaveUnknown(
	repo string,
	path string,
	cause error,
) {
	s.warn("could not tell what stands at "+path+"; leaving it on disk", cause)
	s.warn("prune dead worktree registrations", s.Prune(repo))
}

func (s *Service) reportLeftBehind(path string) {
	exists, err := s.paths.Exists(path)
	var denied problem.Error
	if errors.As(err, &denied) && denied.Kind == problem.KindRefused {
		return
	}
	if err != nil {
		s.warn("could not look for files left at "+path, err)
		return
	}
	if exists {
		s.logger.Warn("worktree: git no longer knows this worktree; its files stay on disk: " + path)
	}
}

func (s *Service) Prune(repo string) error {
	_, err := s.require("worktree prune", repo, 0, "worktree", "prune")
	return err
}

func (s *Service) ResolveHolder(
	repo string,
	branch string,
) (
	holder checkout.Holder,
	err error,
) {
	s.warn("prune dead worktree registrations", s.Prune(repo))
	entries, err := s.List(repo)
	if err != nil {
		return checkout.Holder{}, err
	}
	return s.HolderIn(repo, entries, branch)
}

func (s *Service) HolderIn(
	repo string,
	entries []checkout.Entry,
	branch string,
) (
	holder checkout.Holder,
	err error,
) {
	index := slices.IndexFunc(entries, func(entry checkout.Entry) bool {
		return entry.Branch == branch && !entry.Prunable
	})
	if index < 0 {
		return checkout.Holder{Kind: checkout.Free}, nil
	}
	return s.holderAt(repo, entries[index].Path)
}

func (s *Service) holderAt(
	repo string,
	path string,
) (
	holder checkout.Holder,
	err error,
) {
	if samePath(path, repo) {
		return checkout.Holder{Kind: checkout.HeldByHome, Path: path}, nil
	}
	owned, err := s.owned.Created()
	if err != nil {
		return checkout.Holder{}, fmt.Errorf("worktree: owned worktrees: %w", err)
	}
	if slices.ContainsFunc(owned, func(created string) bool { return samePath(created, path) }) {
		return checkout.Holder{Kind: checkout.HeldByManaged, Path: path}, nil
	}
	spelled, err := s.Spelled(repo, s.spaceRoot(), path)
	if err != nil {
		s.warn("judge holder "+path+"; naming it as git does", err)
		spelled = path
	}
	return checkout.Holder{Kind: checkout.HeldByExternal, Path: spelled}, nil
}

const headRev = "HEAD"

func (s *Service) ParentStart(
	repo string,
	parent checkout.Parent,
) string {
	if parent.Branch == "" {
		return s.detachedHead(parent.Worktree)
	}
	if !s.HasRemoteBranch(repo, parent.Branch) {
		return parent.Branch
	}
	if err := s.fetchBranch(repo, parent.Branch); err != nil {
		s.warn("could not fetch parent from origin; branching from local tip", err)
		return parent.Branch
	}
	tip, err := s.revParse(repo, originPrefix+parent.Branch)
	if err != nil {
		s.warn("origin parent ref unresolved after fetch; branching from local tip", err)
		return parent.Branch
	}
	return tip
}

func (s *Service) detachedHead(worktree string) string {
	if worktree == "" {
		return ""
	}
	head, err := s.revParse(worktree, headRev)
	s.warn("detached parent HEAD unresolved", err)
	return head
}

func (s *Service) Detach(dir string) error {
	_, err := s.require("switch --detach", dir, 0, "switch", "--detach")
	return err
}

func (s *Service) Switch(
	dir string,
	branch string,
) error {
	_, err := s.require("switch", dir, 0, "switch", branch)
	return err
}

func (s *Service) ReattachMain(
	repo string,
	branch string,
) {
	entries, err := s.List(repo)
	mainDetached := len(entries) > 0 && entries[0].Branch == ""
	if err != nil || !mainDetached {
		return
	}
	tip, err := s.revParse(repo, localRefPrefix+branch)
	if err != nil || tip != entries[0].Head {
		return
	}
	s.warn("re-attach main checkout to the default branch (continuing)", s.Switch(repo, branch))
}
