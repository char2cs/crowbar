package integrate

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type refresher struct {
	listing   store.Listing
	refresher store.Refresher
}

func (r refresher) Refresh(
	space string,
	key string,
) error {
	listed, err := r.listing.List(space)
	if err != nil {
		return fmt.Errorf("integrate: list %s: %w", space, err)
	}
	at := slices.IndexFunc(listed, func(stored store.Stored) bool { return stored.Spec.Key == key })
	if at < 0 {
		return nil
	}
	return r.refresher.Refresh(space, listed[at])
}
