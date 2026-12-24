package setup

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
)

type ownerRows struct {
	keys    lineage.Keys
	listing spec.Listing
}

func NewRows(
	keys lineage.Keys,
	listing spec.Listing,
) Rows {
	return ownerRows{keys: keys, listing: listing}
}

func (r ownerRows) OwnerAt(
	space string,
	key string,
) (
	owner lineage.Owner,
	found bool,
	err error,
) {
	owner, found = OwnerOf(r.keys, key)
	if !found || owner.Kind == lineage.KindRepo {
		return owner, found, nil
	}
	specs, err := r.listing.List(space)
	if err != nil {
		return lineage.Owner{}, false, fmt.Errorf("provision: list folders: %w", err)
	}
	for _, listed := range specs {
		if listed.Key == key {
			owner = r.placed(listed)
		}
	}
	return owner, found, nil
}

func (r ownerRows) placed(listed spec.Spec) lineage.Owner {
	owner, _ := r.keys.Placed(listed.Key, listed.Path)
	if listed.State.Phase == spec.PhaseFailed {
		owner.Kind = lineage.KindPlaceholder
	}
	return owner
}
