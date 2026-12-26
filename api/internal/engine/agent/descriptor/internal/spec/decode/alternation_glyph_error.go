package decode

import (
	"fmt"
)

const unknownEvent = "<unknown>"

type AlternationGlyphError struct {
	Event string
	Field string
	Value string
}

func (e *AlternationGlyphError) Error() string {
	event := e.Event
	if event == "" {
		event = unknownEvent
	}
	return fmt.Sprintf(
		"event %q field %q: %q contains the \"||\" glyph — alternation is spelled "+
			"first_present:/any_of:/a list, never joined with ||",
		event, e.Field, e.Value,
	)
}
