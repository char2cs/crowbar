package pull

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pr"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/row"
)

func (s *Puller) adopt(
	space string,
	all []row.Folder,
	target row.Folder,
	request *pr.PullRequest,
) error {
	wanted := pullOf(request) == pr.PullOpen && request.Base != ""
	settled := target.Locked || HasWorktreeParent(all, target)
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
	all []row.Folder,
	target row.Folder,
	branch string,
) (
	base row.Folder,
	found bool,
) {
	for _, candidate := range all {
		sameRepo := candidate.Kind == row.KindWorktree && candidate.Root == target.Root
		if sameRepo && candidate.Branch == branch {
			return candidate, candidate.Key != target.Key
		}
	}
	return row.Folder{}, false
}

func HasWorktreeParent(
	all []row.Folder,
	target row.Folder,
) bool {
	parent, found := ByKey(all, target.Parent)
	return found && parent.Kind == row.KindWorktree
}

func descends(
	all []row.Folder,
	node row.Folder,
	ancestor string,
) bool {
	seen := map[string]bool{}
	for !seen[node.Key] {
		if node.Key == ancestor {
			return true
		}
		seen[node.Key] = true
		parent, found := ByKey(all, node.Parent)
		if !found {
			return false
		}
		node = parent
	}
	return false
}

func ByKey(
	all []row.Folder,
	key string,
) (
	folder row.Folder,
	found bool,
) {
	for _, candidate := range all {
		if candidate.Key == key {
			return candidate, true
		}
	}
	return row.Folder{}, false
}
