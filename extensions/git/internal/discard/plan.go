package discard

import "slices"

type plan struct {
	scope     []Folder
	doomed    []Folder
	survivors []Folder
}

func find(
	all []Folder,
	key string,
) (
	folder Folder,
	err error,
) {
	index := slices.IndexFunc(all, func(candidate Folder) bool {
		return candidate.Key == key
	})
	if index < 0 {
		return Folder{}, NotFoundError{Key: key}
	}
	return all[index], nil
}

func discardPlan(
	all []Folder,
	key string,
) (
	p plan,
	err error,
) {
	target, err := find(all, key)
	if err != nil {
		return plan{}, err
	}
	if target.Kind == KindRepo || target.Locked {
		return plan{}, RefusedError{Key: key, Reason: "only an unlocked worktree can be discarded"}
	}
	p.scope = postOrder(all, []Folder{target})
	p.doomed = slices.DeleteFunc(slices.Clone(p.scope), isNotDoomed)
	p.survivors = slices.DeleteFunc(slices.Clone(p.scope), isNotSurvivor)
	return p, nil
}

func repoPlan(
	all []Folder,
	repo Folder,
) plan {
	members := slices.DeleteFunc(slices.Clone(all), func(folder Folder) bool {
		return folder.Root != repo.Root || folder.Kind == KindRepo || folder.Kind == KindUser
	})
	keys := map[string]bool{}
	for _, member := range members {
		keys[member.Key] = true
	}
	roots := slices.DeleteFunc(slices.Clone(members), func(member Folder) bool {
		return keys[member.Parent]
	})
	doomed := postOrder(members, roots)
	return plan{scope: append([]Folder{repo}, doomed...), doomed: doomed}
}

func isNotDoomed(folder Folder) bool {
	return folder.Kind == KindUser || folder.Locked
}

func isNotSurvivor(folder Folder) bool {
	return folder.Kind == KindUser || !folder.Locked
}
