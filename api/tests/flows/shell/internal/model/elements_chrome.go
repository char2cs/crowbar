package model

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/chrome"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
)

const (
	idSettings       = "settings"
	idSettingsSearch = "settings-search"
	idDialog         = "settings-dialog"
	idFocusPane      = "focus:pane"
	idFocusTab       = "focus:tab"
	idFocusSection   = "focus:section"
	idWindowSize     = "window:size"
	idWindowPosition = "window:position"
	prefixSetting    = "settings-row:"
	prefixSettingLbl = "settings-label:"
	prefixDialog     = "settings-dialog-row:"
	prefixDialogLbl  = "settings-dialog-label:"
	sizeFormat       = "%dx%d"
	positionFormat   = "%d,%d"
)

func (s State) chromeListing() (elements []observe.Element) {
	if s.Settings != nil {
		elements = append(elements, settingsListing(*s.Settings)...)
	}
	if s.Focus != nil {
		elements = append(elements, focusListing(*s.Focus)...)
	}
	if s.Window != nil {
		elements = append(elements, windowListing(*s.Window)...)
	}
	return elements
}

func settingsListing(
	e chrome.SettingsEntry,
) (
	elements []observe.Element,
) {
	elements = []observe.Element{
		element(idSettings, e.Page, nil),
		element(idSettingsSearch, e.Search, nil),
	}
	for _, row := range e.Rows {
		elements = append(elements, element(prefixSetting+row.Key, row.Value, nil), element(prefixSettingLbl+row.Key, row.Label, nil))
	}
	if e.Dialog != nil {
		elements = append(elements, dialogListing(*e.Dialog)...)
	}
	return elements
}

func dialogListing(
	e chrome.SettingsDialog,
) (
	elements []observe.Element,
) {
	elements = []observe.Element{element(idDialog, e.Title, nil)}
	for _, row := range e.Rows {
		elements = append(elements, element(prefixDialog+row.Key, row.Value, nil), element(prefixDialogLbl+row.Key, row.Label, nil))
	}
	return elements
}

func focusListing(
	e chrome.FocusEntry,
) []observe.Element {
	return []observe.Element{
		element(idFocusPane, textOf(e.Pane), nil),
		element(idFocusTab, textOf(e.Tab), nil),
		element(idFocusSection, e.Section, nil),
	}
}

func windowListing(
	e chrome.WindowEntry,
) []observe.Element {
	size := fmt.Sprintf(sizeFormat, e.Width, e.Height)
	position := fmt.Sprintf(positionFormat, e.X, e.Y)
	return []observe.Element{
		element(idWindowSize, size, nil),
		element(idWindowPosition, position, nil),
	}
}

func textOf(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
