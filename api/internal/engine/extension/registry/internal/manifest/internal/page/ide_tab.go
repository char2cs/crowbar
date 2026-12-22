package page

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	whenAny   = "any"
	forThread = "thread"
	forFolder = "folder"
)

type IDETab struct {
	ID    string `yaml:"id"`
	Title string `yaml:"title"`
	Icon  string `yaml:"icon"`
	Entry string `yaml:"entry"`
	When  string `yaml:"when"`
}

func CheckTabs(
	listing check.Listing,
	tabs []IDETab,
) error {
	key := refuse.Member(refuse.KeyContrib, "ide-tabs")
	for index, tab := range tabs {
		if err := validateTab(listing, refuse.Element(key, index), tab); err != nil {
			return err
		}
	}
	return refuse.Duplicate(key, TabIDs(tabs))
}

func validateTab(
	listing check.Listing,
	key string,
	tab IDETab,
) error {
	err := refuse.Fields(
		refuse.Required{Key: refuse.Member(key, "id"), Value: tab.ID},
		refuse.Required{Key: refuse.Member(key, "title"), Value: tab.Title},
		refuse.Required{Key: refuse.Member(key, "icon"), Value: tab.Icon},
	)
	if err != nil {
		return err
	}
	if err = refuse.OneOf(refuse.Member(key, "when"), tab.When, forThread, forFolder, whenAny); err != nil {
		return err
	}
	return check.RequireEntry(listing, refuse.Member(key, "entry"), tab.Entry)
}

func TabIDs(tabs []IDETab) (ids []string) {
	ids = make([]string, 0, len(tabs))
	for _, tab := range tabs {
		ids = append(ids, tab.ID)
	}
	return ids
}
