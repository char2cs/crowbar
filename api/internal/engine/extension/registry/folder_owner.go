package registry

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

type FolderOwner struct {
	ID      extension.ID
	Name    string
	Enabled bool
	Remove  string
}

func (r *Registry) FolderOwners() (
	owners []FolderOwner,
) {
	for _, id := range r.Installed() {
		held, _ := r.lookup(id)
		folders := held.offer.Entry.Contributions.Folders
		if !folders.Owner {
			continue
		}
		owners = append(owners, FolderOwner{
			ID:      id,
			Name:    held.offer.Entry.Name,
			Enabled: held.available,
			Remove:  folders.Remove,
		})
	}
	slices.SortStableFunc(owners, bundledFirst)
	return owners
}

func bundledFirst(
	a FolderOwner,
	b FolderOwner,
) int {
	return cmp.Compare(bundledRank(b), bundledRank(a))
}

func bundledRank(
	owner FolderOwner,
) int {
	if owner.ID == record.ReservedID {
		return 1
	}
	return 0
}
