package shell

import (
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

const (
	prefixPane     = "pane:"
	prefixPaneKind = "pane-kind:"
	prefixPaneTab  = "pane-tab:"
	prefixFile     = "file:"
	prefixTarget   = "target:"
)

func (s State) workbenchListing() (elements []variant.Element) {
	for _, pane := range s.Panes {
		elements = append(elements, pane.listing()...)
	}
	for _, file := range s.Files {
		elements = append(elements, element(prefixFile+file.Path, file.Name, []string{file.Kind, file.Status}))
	}
	for _, target := range s.Targets {
		elements = append(elements, element(prefixTarget+target, target, nil))
	}
	return elements
}

func (e PaneEntry) listing() []variant.Element {
	return []variant.Element{
		element(prefixPane+e.ID, e.Title, e.focusStates()),
		element(prefixPaneKind+e.ID, e.Kind, nil),
		element(prefixPaneTab+e.ID, e.Tab, nil),
	}
}

func (e PaneEntry) focusStates() []string {
	if !e.Focused {
		return nil
	}
	return []string{scenario.StateSelected}
}
