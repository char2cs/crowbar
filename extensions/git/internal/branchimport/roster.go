package branchimport

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

type roster struct {
	byBranch map[string]string
	byKey    map[string]folder.Stored
}

func (s *Service) rosterOf(
	space string,
	repo string,
) (
	found roster,
	err error,
) {
	listed, err := s.deps.Listing.List(space)
	if err != nil {
		return roster{}, fmt.Errorf("branchimport: list %s: %w", space, err)
	}
	found = roster{byBranch: map[string]string{}, byKey: map[string]folder.Stored{}}
	for _, stored := range listed {
		owner, owned := folder.ParseKey(stored.Spec.Key)
		if owned && owner.Root == repo {
			found.add(owner, stored)
		}
	}
	return found, nil
}

func (r roster) add(
	owner folder.Owner,
	stored folder.Stored,
) {
	r.byKey[stored.Spec.Key] = stored
	if branch := branchOf(owner, stored.Spec); branch != "" {
		r.byBranch[branch] = stored.Spec.Key
	}
}

func (r roster) branches() (names []string) {
	for branch := range r.byBranch {
		names = append(names, branch)
	}
	return names
}

func branchOf(
	owner folder.Owner,
	spec folder.Spec,
) string {
	switch owner.Kind {
	case folder.KindPlaceholder:
		return owner.Branch
	case folder.KindWorktree:
		return spec.Style.Label
	case folder.KindRepo:
		return ""
	}
	return ""
}
