package spec

import (
	"errors"
	"fmt"

	"gopkg.in/yaml.v3"
)

type EventTable map[string]EventSpec

func (t *EventTable) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.MappingNode {
		return fmt.Errorf("spec: events: want a mapping, got %v", node.Kind)
	}
	out := make(EventTable, len(node.Content)/yamlPairWidth)
	for i := 0; i+1 < len(node.Content); i += yamlPairWidth {
		name := node.Content[i].Value
		event, err := decodeEvent(node.Content[i+1], name)
		if err != nil {
			return err
		}
		out[name] = event
	}
	*t = out
	return nil
}

func decodeEvent(
	node *yaml.Node,
	name string,
) (
	EventSpec,
	error,
) {
	var event EventSpec
	err := node.Decode(&event)
	if err == nil {
		return event, nil
	}
	var glyph *AlternationGlyphError
	if errors.As(err, &glyph) {
		glyph.Event = name
		return EventSpec{}, glyph
	}
	return EventSpec{}, fmt.Errorf("event %q: %w", name, err)
}
