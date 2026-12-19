package setup

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

func (s *Session) Stored(
	space string,
	key string,
) (
	stored folder.Stored,
	found bool,
	err error,
) {
	listed, err := s.Deps.Listing.List(space)
	if err != nil {
		return folder.Stored{}, false, fmt.Errorf("repoimport: list %s: %w", space, err)
	}
	for _, candidate := range listed {
		if candidate.Spec.Key == key {
			return candidate, true, nil
		}
	}
	return folder.Stored{}, false, nil
}
