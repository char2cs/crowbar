package page

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

type Sidebar struct {
	ID    string `yaml:"id"`
	Title string `yaml:"title"`
	Icon  string `yaml:"icon"`
	Entry string `yaml:"entry"`
	When  string `yaml:"when"`
}

func CheckSidebars(
	listing check.Listing,
	sidebars []Sidebar,
) error {
	key := refuse.Member(refuse.KeyContrib, "sidebars")
	for index, sidebar := range sidebars {
		if err := validateSidebar(listing, refuse.Element(key, index), sidebar); err != nil {
			return err
		}
	}
	return refuse.Duplicate(key, SidebarIDs(sidebars))
}

func validateSidebar(
	listing check.Listing,
	key string,
	sidebar Sidebar,
) error {
	err := refuse.Fields(
		refuse.Required{Key: refuse.Member(key, "id"), Value: sidebar.ID},
		refuse.Required{Key: refuse.Member(key, "title"), Value: sidebar.Title},
		refuse.Required{Key: refuse.Member(key, "icon"), Value: sidebar.Icon},
	)
	if err != nil {
		return err
	}
	if err = check.RequireIcon(listing, refuse.Member(key, "icon"), sidebar.Icon); err != nil {
		return err
	}
	when := refuse.Member(key, "when")
	if err = refuse.OneOf(when, sidebar.When, "", forThread, forFolder, whenAny); err != nil {
		return err
	}
	return check.RequireEntry(listing, refuse.Member(key, "entry"), sidebar.Entry)
}

func SidebarIDs(sidebars []Sidebar) (ids []string) {
	ids = make([]string, 0, len(sidebars))
	for _, sidebar := range sidebars {
		ids = append(ids, sidebar.ID)
	}
	return ids
}
