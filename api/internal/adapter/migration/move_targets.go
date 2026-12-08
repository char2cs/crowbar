package migration

type moveTargets struct {
	folders   map[string]struct{}
	checkouts map[string]string
}

func newMoveTargets(
	plan folderPlan,
	items []folderItem,
) (
	targets moveTargets,
) {
	targets = moveTargets{folders: map[string]struct{}{}, checkouts: map[string]string{}}
	for _, item := range items {
		if item.folder.ID != "" {
			targets.folders[item.folder.ID] = struct{}{}
		}
	}
	for repo, checkout := range plan.checkouts {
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
