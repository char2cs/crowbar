package schedule

import "fmt"

func (s *Service) adopt(
	space string,
	all []Folder,
	target Folder,
	request *PullRequest,
) error {
	wanted := pullOf(request) == PullOpen && request.Base != ""
	settled := target.Locked || hasWorktreeParent(all, target)
	if !wanted || settled {
		return nil
	}
	parent, found := baseOf(all, target, request.Base)
	if !found || descends(all, parent, target.Key) {
		return nil
	}
	if err := s.deps.Folders.Reparent(space, target.Key, parent.Key); err != nil {
		return fmt.Errorf("schedule: reparent %s: %w", target.Key, err)
	}
	return nil
}

func baseOf(
	all []Folder,
	target Folder,
	branch string,
) (
	base Folder,
	found bool,
) {
	for _, candidate := range all {
		sameRepo := candidate.Kind == KindWorktree && candidate.Root == target.Root
		if sameRepo && candidate.Branch == branch {
			return candidate, candidate.Key != target.Key
		}
	}
	return Folder{}, false
}

func hasWorktreeParent(
	all []Folder,
	target Folder,
) bool {
	parent, found := byKey(all, target.Parent)
	return found && parent.Kind == KindWorktree
}

func descends(
	all []Folder,
	node Folder,
	ancestor string,
) bool {
	seen := map[string]bool{}
	for !seen[node.Key] {
		if node.Key == ancestor {
			return true
		}
		seen[node.Key] = true
		parent, found := byKey(all, node.Parent)
		if !found {
			return false
		}
		node = parent
	}
	return false
}

func byKey(
	all []Folder,
	key string,
) (
	folder Folder,
	found bool,
) {
	for _, candidate := range all {
		if candidate.Key == key {
			return candidate, true
		}
	}
	return Folder{}, false
}
