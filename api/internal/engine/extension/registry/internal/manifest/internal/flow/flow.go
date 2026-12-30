package flow

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

func Check(
	listing check.Listing,
	flows []Declaration,
) error {
	key := refuse.Member(refuse.KeyContrib, "flows")
	for index, declared := range flows {
		if err := validate(listing, refuse.Element(key, index), declared); err != nil {
			return err
		}
	}
	return refuse.Duplicate(key, IDs(flows))
}

func IDs(flows []Declaration) (ids []string) {
	ids = make([]string, 0, len(flows))
	for _, declared := range flows {
		ids = append(ids, declared.ID)
	}
	return ids
}

func validate(
	listing check.Listing,
	key string,
	declared Declaration,
) error {
	if !check.IsToken(declared.ID) {
		return refuse.Reject(refuse.Member(key, "id"), refuse.ReasonToken)
	}
	err := refuse.Fields(
		refuse.Required{Key: refuse.Member(key, "question"), Value: declared.Question},
		refuse.Required{Key: refuse.Member(key, "instructions"), Value: declared.Instructions},
	)
	if err != nil {
		return err
	}
	if err = check.RequireFile(listing, refuse.Member(key, "instructions"), declared.Instructions); err != nil {
		return err
	}
	return validateBadge(listing, refuse.Member(key, "badge"), declared.Badge)
}

func validateBadge(
	listing check.Listing,
	key string,
	badge *Badge,
) error {
	if badge == nil {
		return nil
	}
	err := refuse.Fields(
		refuse.Required{Key: refuse.Member(key, "icon"), Value: badge.Icon},
		refuse.Required{Key: refuse.Member(key, "label"), Value: badge.Label},
	)
	if err != nil {
		return err
	}
	return check.RequireIcon(listing, refuse.Member(key, "icon"), badge.Icon)
}
