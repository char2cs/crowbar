package branchimport

import (
	"fmt"

	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type roster struct {
	byBranch map[string]string
	byKey    map[string]store.Stored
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
	found = roster{byBranch: map[string]string{}, byKey: map[string]store.Stored{}}
	for _, stored := range listed {
		owner, owned := folderowner.ParseKey(stored.Spec.Key)
		if owned && owner.Root == repo {
			found.add(owner, stored)
		}
	}
	return found, nil
}

func (r roster) add(
	owner folderowner.Owner,
	stored store.Stored,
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
