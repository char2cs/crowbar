package branchout

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

type chips struct {
	listing   folder.Listing
	refresher folder.Refresher
}

func (c chips) Refresh(
	space string,
	key string,
) error {
	listed, err := c.listing.List(space)
	if err != nil {
		return fmt.Errorf("branchout: list %s: %w", space, err)
	}
	for _, stored := range listed {
		if stored.Spec.Key == key {
			return c.refresher.Refresh(space, stored)
		}
	}
	return nil
}
