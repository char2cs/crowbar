package page

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/visibility"
)

const (
	whenAny         = "any"
	whenOwnThread   = "own-thread"
	forThread       = "thread"
	forFolder       = "folder"
	narrowBelow     = "below"
	reasonFixedWhen = "a fixed tab is only for when: own-thread"
	reasonOneFixed  = "at most one tab may be fixed"
)

type IDETab struct {
	ID     string          `yaml:"id"`
	Title  string          `yaml:"title"`
	Icon   string          `yaml:"icon"`
	Entry  string          `yaml:"entry"`
	When   visibility.List `yaml:"when"`
	Fixed  bool            `yaml:"fixed"`
	Narrow string          `yaml:"narrow"`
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
	if err := validateOneFixed(key, tabs); err != nil {
		return err
	}
	return refuse.Duplicate(key, TabIDs(tabs))
}

func validateOneFixed(
	key string,
	tabs []IDETab,
) error {
	fixed := 0
	for _, tab := range tabs {
		if tab.Fixed {
			fixed++
		}
	}
	if fixed > 1 {
		return refuse.Reject(key, reasonOneFixed)
	}
	return nil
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
	if err = validatePlaces(key, tab); err != nil {
		return err
	}
	if err = check.RequireIcon(listing, refuse.Member(key, "icon"), tab.Icon); err != nil {
		return err
	}
	return check.RequireEntry(listing, refuse.Member(key, "entry"), tab.Entry)
}

func validatePlaces(
	key string,
	tab IDETab,
) error {
	err := visibility.Check(refuse.Member(key, "when"), tab.When, forThread, forFolder, whenAny, whenOwnThread)
	if err != nil {
		return err
	}
	ownOnly := slices.Equal(tab.When, visibility.List{whenOwnThread})
	if tab.Fixed && !ownOnly {
		return refuse.Reject(refuse.Member(key, "fixed"), reasonFixedWhen)
	}
	return refuse.OneOf(refuse.Member(key, "narrow"), tab.Narrow, "", narrowBelow)
}

func TabIDs(tabs []IDETab) (ids []string) {
	ids = make([]string, 0, len(tabs))
	for _, tab := range tabs {
		ids = append(ids, tab.ID)
	}
	return ids
}
