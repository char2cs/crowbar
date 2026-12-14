package migration

type handoffOwners struct {
	keys map[string]string
}

func newHandoffOwners(
	repos []legacyRepository,
	workspaces []legacyWorkspace,
) (
	owners handoffOwners,
) {
	owners = handoffOwners{keys: map[string]string{}}
	roots := map[string]string{}
	for _, repo := range repos {
		roots[repo.ID] = repo.Path
	}
	for _, ws := range workspaces {
		root, known := roots[ws.RepositoryID]
		if !known || handoffWithoutFolder(ws) {
			continue
		}
		owners.keys[ws.ID] = handoffOwnerKey(root, ws)
	}
	return owners
}

func (o handoffOwners) key(
	workspaceID string,
) (
	key string,
	ok bool,
) {
	key, ok = o.keys[workspaceID]
	return key, ok
}

func handoffWithoutFolder(
	ws legacyWorkspace,
) (
	without bool,
) {
	isHome := ws.Kind == legacyKindHome
	isDeleted := ws.Status == legacyStatusDeleted
	return isHome || isDeleted
}

func handoffOwnerKey(
	root string,
	ws legacyWorkspace,
) (
	key string,
) {
	repo := "repo:" + root
	hasPath := ws.CheckoutPath != "" && ws.Provisioning != legacyPlaceholder
	switch {
	case !hasPath:
		return repo + "/branch:" + ws.RefName
	case ws.CheckoutPath == root:
		return repo
	default:
		return repo + "/wt:" + ws.CheckoutPath
	}
}
