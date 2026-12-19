package row

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type Refresher struct {
	Listing   store.Listing
	Refresher store.Refresher
}

func (r Refresher) Refresh(
	space string,
	key string,
) error {
	listed, err := r.Listing.List(space)
	if err != nil {
		return fmt.Errorf("integrate: list %s: %w", space, err)
	}
	at := slices.IndexFunc(listed, func(stored store.Stored) bool { return stored.Spec.Key == key })
	if at < 0 {
		return nil
	}
	return r.Refresher.Refresh(space, listed[at])
}
