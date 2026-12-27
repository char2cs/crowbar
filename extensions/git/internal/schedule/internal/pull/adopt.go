package pull

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

func (s *forgePoller) adopt(
	space string,
	near []row.Folder,
	target row.Folder,
	request *pr.PullRequest,
) (
	moved bool,
	err error,
) {
	if request == nil || request.Status != string(pr.PullOpen) {
		return false, nil
	}
	_, nested := row.ParentOf(near, target)
	if target.Locked || nested {
		return false, nil
	}
	parent, found := baseOf(near, target, request.Base)
	if !found || descends(near, parent, target.Key) {
		return false, nil
	}
	if err = s.deps.Folders.Reparent(space, target.Key, parent.Key); err != nil {
		return false, fmt.Errorf("schedule: reparent %s: %w", target.Key, err)
	}
	return true, nil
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
		if candidate.Pollable() && candidate.Branch == branch {
			return candidate, candidate.Key != target.Key
		}
	}
	return row.Folder{}, false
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
		parent, found := row.ByKey(all, node.Parent)
		if !found {
			return false
		}
		node = parent
	}
	return false
}
