package integrate

import "fmt"

func (s *Service) ParentFromPR(req PRParentRequest) error {
	if req.TargetBranch == "" {
		return nil
	}
	all, err := s.tree(req.Space)
	if err != nil {
		return err
	}
	child, found := all.find(req.Key)
	if !found || !adoptable(all, child) {
		return nil
	}
	parent, found := prCandidate(all, child, req.TargetBranch)
	if !found {
		return nil
	}
	if err = s.deps.Folders.Move(req.Space, child.Key, parent.Key); err != nil {
		return fmt.Errorf("integrate: parent %s from PR: %w", child.Key, err)
	}
	return nil
}

func hasWorktreeParent(
	all tree,
	child Folder,
) bool {
	parent, found := all.ownedParent(child)
	return found && parent.Kind != KindRepo
}

func adoptable(
	all tree,
	child Folder,
) bool {
	if child.Kind != KindWorktree || child.Locked {
		return false
	}
	return !hasWorktreeParent(all, child)
}

func prCandidate(
	all tree,
	child Folder,
	branch string,
) (
	parent Folder,
	found bool,
) {
	for _, candidate := range all {
		if !onBranch(candidate, child, branch) {
			continue
		}
		if skipped(all, candidate, child) {
			return Folder{}, false
		}
		return candidate, true
	}
	return Folder{}, false
}

func onBranch(
	candidate Folder,
	child Folder,
	branch string,
) bool {
	if candidate.Kind == KindUser {
		return false
	}
	return candidate.Root == child.Root && candidate.Branch == branch
}

func skipped(
	all tree,
	candidate Folder,
	child Folder,
) bool {
	if candidate.Key == child.Key || candidate.Key == child.Parent {
		return true
	}
	return all.descends(candidate.Key, child.Key)
}
