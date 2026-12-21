package panel

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	whenAny             = "any"
	forThread           = "thread"
	forFolder           = "folder"
	reasonOneThreadView = "at most one view may be for: thread"
)

func CheckPages(parsed document.Manifest) error {
	contributes := parsed.Contributes
	if err := validateTabs(parsed, contributes.IDETabs); err != nil {
		return err
	}
	if err := validateViews(parsed, contributes.Views); err != nil {
		return err
	}
	return validateSidebars(parsed, contributes.Sidebars)
}

func validateTabs(
	parsed document.Manifest,
	tabs []document.IDETab,
) error {
	key := refuse.Member(refuse.KeyContrib, "ide-tabs")
	for index, tab := range tabs {
		if err := validateTab(parsed, refuse.Element(key, index), tab); err != nil {
			return err
		}
	}
	return refuse.Duplicate(key, action.TabIDs(tabs))
}

func validateTab(
	parsed document.Manifest,
	key string,
	tab document.IDETab,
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
	return check.RequireEntry(parsed, refuse.Member(key, "entry"), tab.Entry)
}

func validateViews(
	parsed document.Manifest,
	views []document.View,
) error {
	key := refuse.Member(refuse.KeyContrib, "views")
	threadViews := 0
	ids := make([]string, 0, len(views))
	for index, view := range views {
		if err := validateView(parsed, refuse.Element(key, index), view); err != nil {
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
	parsed document.Manifest,
	key string,
	view document.View,
) error {
	if err := refuse.Fields(refuse.Required{Key: refuse.Member(key, "id"), Value: view.ID}); err != nil {
		return err
	}
	if err := refuse.OneOf(refuse.Member(key, "for"), view.For, forFolder, forThread); err != nil {
		return err
	}
	return check.RequireEntry(parsed, refuse.Member(key, "entry"), view.Entry)
}

func validateSidebars(
	parsed document.Manifest,
	sidebars []document.Sidebar,
) error {
	key := refuse.Member(refuse.KeyContrib, "sidebars")
	for index, sidebar := range sidebars {
		if err := validateSidebar(parsed, refuse.Element(key, index), sidebar); err != nil {
			return err
		}
	}
	return refuse.Duplicate(key, action.SidebarIDs(sidebars))
}

func validateSidebar(
	parsed document.Manifest,
	key string,
	sidebar document.Sidebar,
) error {
	err := refuse.Fields(
		refuse.Required{Key: refuse.Member(key, "id"), Value: sidebar.ID},
		refuse.Required{Key: refuse.Member(key, "title"), Value: sidebar.Title},
		refuse.Required{Key: refuse.Member(key, "icon"), Value: sidebar.Icon},
	)
	if err != nil {
		return err
	}
	return check.RequireEntry(parsed, refuse.Member(key, "entry"), sidebar.Entry)
}
