package shell

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

const (
	idSettings       = "settings"
	idSettingsSearch = "settings-search"
	idFocusPane      = "focus:pane"
	idFocusTab       = "focus:tab"
	idFocusSection   = "focus:section"
	idWindowSize     = "window:size"
	idWindowPosition = "window:position"
	prefixSetting    = "settings-row:"
	prefixSettingLbl = "settings-label:"
	sizeFormat       = "%dx%d"
	positionFormat   = "%d,%d"
)

func (s State) chromeListing() (elements []variant.Element) {
	if s.Settings != nil {
		elements = append(elements, s.Settings.listing()...)
	}
	if s.Focus != nil {
		elements = append(elements, s.Focus.listing()...)
	}
	if s.Window != nil {
		elements = append(elements, s.Window.listing()...)
	}
	return elements
}

func (e SettingsEntry) listing() (elements []variant.Element) {
	elements = []variant.Element{
		element(idSettings, e.Page, nil),
		element(idSettingsSearch, e.Search, nil),
	}
	for _, row := range e.Rows {
		elements = append(elements, element(prefixSetting+row.Key, row.Value, nil), element(prefixSettingLbl+row.Key, row.Label, nil))
	}
	return elements
}

func (e FocusEntry) listing() []variant.Element {
	return []variant.Element{
		element(idFocusPane, textOf(e.Pane), nil),
		element(idFocusTab, textOf(e.Tab), nil),
		element(idFocusSection, e.Section, nil),
	}
}

func (e WindowEntry) listing() []variant.Element {
	size := fmt.Sprintf(sizeFormat, e.Width, e.Height)
	position := fmt.Sprintf(positionFormat, e.X, e.Y)
	return []variant.Element{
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
