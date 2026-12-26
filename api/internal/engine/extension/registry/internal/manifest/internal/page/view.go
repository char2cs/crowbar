package page

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const reasonOneThreadView = "at most one view may be for: thread"

type View struct {
	ID    string `yaml:"id"`
	Entry string `yaml:"entry"`
	For   string `yaml:"for"`
}

func CheckViews(
	listing check.Listing,
	views []View,
) error {
	key := refuse.Member(refuse.KeyContrib, "views")
	threadViews := 0
	ids := make([]string, 0, len(views))
	for index, view := range views {
		if err := validateView(listing, refuse.Element(key, index), view); err != nil {
			return err
		}
		ids = append(ids, view.ID)
		if view.For == forThread {
			threadViews++
		}
	}
	if threadViews > 1 {
		return refuse.Reject(key, reasonOneThreadView)
	}
	return refuse.Duplicate(key, ids)
}

func validateView(
	listing check.Listing,
	key string,
	view View,
) error {
	if err := refuse.Fields(refuse.Required{Key: refuse.Member(key, "id"), Value: view.ID}); err != nil {
		return err
	}
	if err := refuse.OneOf(refuse.Member(key, "for"), view.For, forFolder, forThread); err != nil {
		return err
	}
	return check.RequireEntry(listing, refuse.Member(key, "entry"), view.Entry)
}

func CheckSettingsPage(
	listing check.Listing,
	entry string,
) error {
	if entry == "" {
		return nil
	}
	return check.RequireEntry(listing, refuse.Member(refuse.KeyContrib, "settings-page"), entry)
}
