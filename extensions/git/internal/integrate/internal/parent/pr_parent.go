package parent

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
)

func (s *Parenter) ParentFromPR(req PRParentRequest) error {
	if req.TargetBranch == "" {
		return nil
	}
	all, err := s.Tree(req.Space)
	if err != nil {
		return err
	}
	child, found := all.Find(req.Key)
	if !found || !adoptable(all, child) {
		return nil
	}
	parent, found := prCandidate(all, child, req.TargetBranch)
	if !found {
		return nil
	}
	if err = s.Deps.Folders.Move(req.Space, child.Key, parent.Key); err != nil {
		return fmt.Errorf("integrate: parent %s from PR: %w", child.Key, err)
	}
	return nil
}

func hasWorktreeParent(
	all lifecycle.Tree,
	child kind.Folder,
) bool {
	parent, found := all.OwnedParent(child)
	return found && parent.Kind != kind.Repo
}

func adoptable(
	all lifecycle.Tree,
	child kind.Folder,
) bool {
	if child.Kind != kind.Worktree || child.Locked {
		return false
	}
	return !hasWorktreeParent(all, child)
}

func prCandidate(
	all lifecycle.Tree,
	child kind.Folder,
	branch string,
) (
	parent kind.Folder,
	found bool,
) {
	for _, candidate := range all {
		if !onBranch(candidate, child, branch) {
			continue
		}
		if skipped(all, candidate, child) {
			return kind.Folder{}, false
		}
		return candidate, true
	}
	return kind.Folder{}, false
}

func onBranch(
	candidate kind.Folder,
	child kind.Folder,
	branch string,
) bool {
	if candidate.Kind == kind.User {
		return false
	}
	return candidate.Root == child.Root && candidate.Branch == branch
}

func skipped(
	all lifecycle.Tree,
	candidate kind.Folder,
	child kind.Folder,
) bool {
	if candidate.Key == child.Key || candidate.Key == child.Parent {
		return true
	}
	return all.Descends(candidate.Key, child.Key)
}
