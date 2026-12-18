package row

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

type Chips struct {
	Listing   folder.Listing
	Refresher folder.Refresher
}

func (c Chips) Refresh(
	space string,
	key string,
) error {
	listed, err := c.Listing.List(space)
	if err != nil {
		return fmt.Errorf("branchout: list %s: %w", space, err)
	}
	at := slices.IndexFunc(listed, func(stored folder.Stored) bool { return stored.Spec.Key == key })
	if at < 0 {
		return nil
	}
	return c.Refresher.Refresh(space, listed[at])
}
