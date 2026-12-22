package move

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan"
)

type moveTargets struct {
	folders   map[string]struct{}
	checkouts map[string]string
}

func NewTargets(
	plan folderplan.Plan,
	items []folderplan.Item,
) (
	targets moveTargets,
) {
	targets = moveTargets{folders: map[string]struct{}{}, checkouts: map[string]string{}}
	for _, item := range items {
		if item.Folder.ID != "" {
			targets.folders[item.Folder.ID] = struct{}{}
		}
	}
	for repo, checkout := range plan.Checkouts {
		targets.checkouts[checkout.ID] = repo
	}
	return targets
}

func (t moveTargets) folderOf(
	to string,
) (
	folder string,
	migrated bool,
) {
	if t.has(to) {
		return to, true
	}
	repo, isCheckout := t.checkouts[to]
	if isCheckout && t.has(repo) {
		return repo, true
	}
	return "", false
}

func (t moveTargets) has(
	id string,
) (
	has bool,
) {
	_, has = t.folders[id]
	return has
}
