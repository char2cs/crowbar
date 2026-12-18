package branchout

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type chips struct {
	listing   store.Listing
	refresher store.Refresher
}

func (c chips) Refresh(
	space string,
	key string,
) error {
	listed, err := c.listing.List(space)
	if err != nil {
		return fmt.Errorf("branchout: list %s: %w", space, err)
	}
	at := slices.IndexFunc(listed, func(stored store.Stored) bool { return stored.Spec.Key == key })
	if at < 0 {
		return nil
	}
	return c.refresher.Refresh(space, listed[at])
}
