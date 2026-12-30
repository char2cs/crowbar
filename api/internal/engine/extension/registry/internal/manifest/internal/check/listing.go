package check

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

type Listing struct {
	UI    string
	Files map[string]string
}

func RequireFile(
	listing Listing,
	key string,
	name string,
) error {
	if _, listed := listing.Files[name]; !listed {
		return refuse.Rejectf(key, reasonNotListed, name)
	}
	return nil
}

func RequireIcon(
	listing Listing,
	key string,
	icon string,
) error {
	if !strings.HasSuffix(icon, drawingSuffix) {
		return nil
	}
	return RequireFile(listing, key, icon)
}

func RequireEntry(
	listing Listing,
	key string,
	entry string,
) error {
	if listing.UI == "" {
		return refuse.Reject(key, reasonNoUI)
	}
	name, _, _ := strings.Cut(entry, entrySeparator)
	if !strings.HasPrefix(name, listing.UI) {
		return refuse.Rejectf(key, reasonEntryUnder, name, listing.UI)
	}
	return RequireFile(listing, key, name)
}
