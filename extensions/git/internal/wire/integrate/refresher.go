package integrate

import (
	"fmt"
	"slices"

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
	at := slices.IndexFunc(listed, func(stored folder.Stored) bool { return stored.Spec.Key == key })
	if at < 0 {
		return nil
	}
	return r.refresher.Refresh(space, listed[at])
}
