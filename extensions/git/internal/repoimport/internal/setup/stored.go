package setup

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type Lookup interface {
	Stored(
		space string,
		key string,
	) (
		stored folder.Stored,
		found bool,
		err error,
	)
}

type lookup struct {
	listing folder.Listing
}

func NewLookup(listing folder.Listing) Lookup {
	return &lookup{listing: listing}
}

func (s *lookup) Stored(
	space string,
	key string,
) (
	stored store.Stored,
	found bool,
	err error,
) {
	listed, err := s.listing.List(space)
	if err != nil {
		return store.Stored{}, false, fmt.Errorf("repoimport: list %s: %w", space, err)
	}
	for _, candidate := range listed {
		if candidate.Spec.Key == key {
			return candidate, true, nil
		}
	}
	return store.Stored{}, false, nil
}
