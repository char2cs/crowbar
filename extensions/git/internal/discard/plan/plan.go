package plan

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
)

type Plan struct {
	Scope     []tree.Folder
	Doomed    []tree.Folder
	Survivors []tree.Folder
}

func Find(
	all []tree.Folder,
	key string,
) (
	folder tree.Folder,
	err error,
) {
	index := slices.IndexFunc(all, func(candidate tree.Folder) bool {
		return candidate.Key == key
	})
	if index < 0 {
		return tree.Folder{}, fault.NotFoundError{Key: key}
	}
	return all[index], nil
}

func DiscardPlan(
	all []tree.Folder,
	key string,
) (
	p Plan,
	err error,
) {
	target, err := Find(all, key)
	if err != nil {
		return Plan{}, err
	}
	if target.Kind == tree.KindRepo || target.Locked {
		return Plan{}, fault.RefusedError{Key: key, Reason: "only an unlocked worktree can be discarded"}
	}
	p.Scope = postOrder(all, []tree.Folder{target})
	p.Doomed = slices.DeleteFunc(slices.Clone(p.Scope), isNotDoomed)
	p.Survivors = slices.DeleteFunc(slices.Clone(p.Scope), isNotSurvivor)
	return p, nil
}

func RepoPlan(
	all []tree.Folder,
	repo tree.Folder,
) Plan {
	members := slices.DeleteFunc(slices.Clone(all), func(folder tree.Folder) bool {
		return folder.Root != repo.Root || folder.Kind == tree.KindRepo || folder.Kind == tree.KindUser
	})
	keys := map[string]bool{}
	for _, member := range members {
		keys[member.Key] = true
	}
	roots := slices.DeleteFunc(slices.Clone(members), func(member tree.Folder) bool {
		return keys[member.Parent]
	})
	doomed := postOrder(members, roots)
	return Plan{Scope: append([]tree.Folder{repo}, doomed...), Doomed: doomed}
}

func isNotDoomed(folder tree.Folder) bool {
	return folder.Kind == tree.KindUser || folder.Locked
}

func isNotSurvivor(folder tree.Folder) bool {
	return folder.Kind == tree.KindUser || !folder.Locked
}
