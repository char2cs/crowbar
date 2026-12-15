package integrate

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

type refresher struct {
	listing   folder.Listing
	refresher folder.Refresher
}

func (r refresher) Refresh(
	space string,
	key string,
) error {
	listed, err := r.listing.List(space)
	if err != nil {
		return fmt.Errorf("integrate: list %s: %w", space, err)
	}
	for _, stored := range listed {
		if stored.Spec.Key == key {
			return r.refresher.Refresh(space, stored)
		}
	}
	return nil
}
