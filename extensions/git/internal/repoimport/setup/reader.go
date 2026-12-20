package setup

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type reader struct {
	listing store.Listing
}

func (s *reader) Stored(
	space string,
	key string,
) (
	stored store.Entry,
	found bool,
	err error,
) {
	listed, err := s.listing.List(space)
	if err != nil {
		return store.Entry{}, false, fmt.Errorf("repoimport: list %s: %w", space, err)
	}
	for _, candidate := range listed {
		if candidate.Spec.Key == key {
			return candidate, true, nil
		}
	}
	return store.Entry{}, false, nil
}

func NewLookup(listing store.Listing) Lookup {
	return &reader{listing: listing}
}
