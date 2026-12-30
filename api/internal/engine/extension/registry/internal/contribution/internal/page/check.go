package page

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
)

const (
	whenAny             = "any"
	forThread           = "thread"
	forFolder           = "folder"
	whenOwnThread       = "own-thread"
	reasonOneThreadView = "at most one view may be for: thread"
)

func Check(
	tabs []IDETab,
	views []View,
	sidebars []Sidebar,
) error {
	if err := checkTabs(tabs); err != nil {
		return err
	}
	if err := checkViews(views); err != nil {
		return err
	}
	return checkSidebars(sidebars)
}

func checkTabs(tabs []IDETab) error {
	key := check.Member(check.KeyContrib, "ide-tabs")
	ids := make([]string, 0, len(tabs))
	for index, tab := range tabs {
		at := check.Element(key, index)
		err := check.Fields(
			check.Field{Key: check.Member(at, "id"), Value: tab.ID},
			check.Field{Key: check.Member(at, "title"), Value: tab.Title},
			check.Field{Key: check.Member(at, "icon"), Value: tab.Icon},
			check.Field{Key: check.Member(at, "entry"), Value: tab.Entry},
		)
		if err != nil {
			return err
		}
		if err = check.Places(check.Member(at, "when"), tab.When, forThread, forFolder, whenAny, whenOwnThread); err != nil {
			return err
		}
		ids = append(ids, tab.ID)
	}
	return check.Duplicate(key, ids)
}

func checkViews(views []View) error {
	key := check.Member(check.KeyContrib, "views")
	threadViews := 0
	ids := make([]string, 0, len(views))
	for index, view := range views {
		at := check.Element(key, index)
		err := check.Fields(
			check.Field{Key: check.Member(at, "id"), Value: view.ID},
			check.Field{Key: check.Member(at, "entry"), Value: view.Entry},
		)
		if err != nil {
			return err
		}
		if err = check.OneOf(check.Member(at, "for"), view.For, forFolder, forThread); err != nil {
			return err
		}
		ids = append(ids, view.ID)
		if view.For == forThread {
			threadViews++
		}
	}
	if threadViews > 1 {
		return check.Reject(key, reasonOneThreadView)
	}
	return check.Duplicate(key, ids)
}

func checkSidebars(sidebars []Sidebar) error {
	key := check.Member(check.KeyContrib, "sidebars")
	ids := make([]string, 0, len(sidebars))
	for index, sidebar := range sidebars {
		at := check.Element(key, index)
		err := check.Fields(
			check.Field{Key: check.Member(at, "id"), Value: sidebar.ID},
			check.Field{Key: check.Member(at, "title"), Value: sidebar.Title},
			check.Field{Key: check.Member(at, "icon"), Value: sidebar.Icon},
			check.Field{Key: check.Member(at, "entry"), Value: sidebar.Entry},
		)
		if err != nil {
			return err
		}
		when := check.Member(at, "when")
		if err = check.OneOf(when, sidebar.When, "", forThread, forFolder, whenAny); err != nil {
			return err
		}
		ids = append(ids, sidebar.ID)
	}
	return check.Duplicate(key, ids)
}
