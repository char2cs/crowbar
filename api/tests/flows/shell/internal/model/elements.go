package model

import (
	"strconv"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/workbench"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
)

const (
	idScreen          = "screen"
	idBackend         = "backend"
	idTheme           = "theme"
	idModal           = "modal"
	idPopover         = "popover"
	prefixHost        = "host:"
	prefixSpace       = "space:"
	prefixTree        = "tree:"
	prefixTab         = "tab:"
	prefixToast       = "toast:"
	prefixSaid        = "toast-said:"
	prefixField       = "modal-field:"
	prefixRowActivity = "tree-activity:"
)

func (s State) Listing() (elements []observe.Element) {
	elements = append(elements, element(idScreen, s.Screen, nil), element(idTheme, s.Theme, nil))
	if s.Backend != "" {
		elements = append(elements, element(idBackend, s.Backend, nil))
	}
	for _, host := range s.Hosts {
		elements = append(elements, element(prefixHost+host.Name, host.State, nil))
	}
	for _, space := range s.Spaces {
		elements = append(elements, element(prefixSpace+space.ID, space.Name, selectedSpace(space)))
	}
	for _, row := range s.Tree {
		elements = append(elements, element(prefixTree+row.ID, row.Label, row.State))
		elements = append(elements, element(prefixRowActivity+row.ID, row.Activity, nil))
	}
	for _, tab := range s.Tabs {
		elements = append(elements, element(prefixTab+tab.ID, tab.Title, selectedTab(tab)))
	}
	for index, toast := range s.Toasts {
		elements = append(elements, element(prefixToast+strconv.Itoa(index), toast.Text, []string{toast.Kind}))
		elements = append(elements, element(prefixSaid+toast.Text, toast.Text, []string{toast.Kind}))
	}
	if s.Modal != nil {
		elements = append(elements, element(idModal, s.Modal.Name, nil))
		for _, field := range s.Modal.Fields {
			elements = append(elements, element(prefixField+field.Name, field.Value, nil))
		}
	}
	if s.Popover != "" {
		elements = append(elements, element(idPopover, s.Popover, nil))
	}
	elements = append(elements, s.workbenchListing()...)
	return append(elements, s.chromeListing()...)
}

func element(
	id string,
	text string,
	states []string,
) observe.Element {
	if states == nil {
		states = []string{}
	}
	return observe.Element{ID: id, Text: text, States: states}
}

func selectedSpace(space workbench.SpaceEntry) []string {
	if !space.Active {
		return nil
	}
	return []string{gesture.StateSelected}
}

func selectedTab(tab workbench.TabEntry) []string {
	if !tab.Active {
		return nil
	}
	return []string{gesture.StateSelected}
}
