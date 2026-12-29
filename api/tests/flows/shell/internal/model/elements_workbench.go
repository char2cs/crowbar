package model

import (
	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/workbench"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
)

const (
	prefixPane      = "pane:"
	prefixPaneKind  = "pane-kind:"
	prefixPaneTab   = "pane-tab:"
	prefixPaneStrip = "pane-strip:"
	prefixFile      = "file:"
	prefixTarget    = "target:"
)

func (s State) workbenchListing() (elements []observe.Element) {
	for _, pane := range s.Panes {
		elements = append(elements, paneListing(pane)...)
	}
	for _, file := range s.Files {
		elements = append(elements, element(prefixFile+file.Path, file.Name, []string{file.Kind, file.Status}))
	}
	for _, target := range s.Targets {
		elements = append(elements, element(prefixTarget+target, target, nil))
	}
	return elements
}

func paneListing(
	e workbench.PaneEntry,
) []observe.Element {
	return []observe.Element{
		element(prefixPane+e.ID, e.Title, paneFocusStates(e)),
		element(prefixPaneKind+e.ID, e.Kind, nil),
		element(prefixPaneTab+e.ID, e.Tab, nil),
		element(prefixPaneStrip+e.ID, e.Title, paneStripStates(e)),
	}
}

func paneFocusStates(
	e workbench.PaneEntry,
) []string {
	if !e.Focused {
		return nil
	}
	return []string{gesture.StateSelected}
}

func paneStripStates(
	e workbench.PaneEntry,
) []string {
	if !e.Selected {
		return nil
	}
	return []string{gesture.StateSelected}
}
