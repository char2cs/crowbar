package plan

import (
	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type Roster struct {
	ByBranch map[string]string
	ByKey    map[string]store.Entry
}

func (r Roster) Add(
	owner folderowner.Owner,
	stored store.Entry,
) {
	r.ByKey[stored.Spec.Key] = stored
	if branch := BranchOf(owner, stored.Spec); branch != "" {
		r.ByBranch[branch] = stored.Spec.Key
	}
}

func (r Roster) Unplaced(
	owner folderowner.Owner,
	key string,
) bool {
	return owner.Kind == folderowner.KindPlaceholder && r.ByKey[key].Spec.Path == nil
}

func (r Roster) Branches() (names []string) {
	for branch := range r.ByBranch {
		names = append(names, branch)
	}
	return names
}

func BranchOf(
	owner folderowner.Owner,
	spec record.Spec,
) string {
	switch owner.Kind {
	case folderowner.KindPlaceholder:
		return owner.Branch
	case folderowner.KindWorktree:
		return spec.Style.Label
	case folderowner.KindRepo:
		return ""
	}
	return ""
}
