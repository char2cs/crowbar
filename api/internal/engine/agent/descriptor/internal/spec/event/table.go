package event

import (
	"errors"
	"fmt"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/decode"
)

type Table map[string]Spec

func (t *Table) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.MappingNode {
		return fmt.Errorf("spec: events: want a mapping, got %v", node.Kind)
	}
	out := make(Table, len(node.Content)/decode.YamlPairWidth)
	for i := 0; i+1 < len(node.Content); i += decode.YamlPairWidth {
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
	Spec,
	error,
) {
	var event Spec
	err := node.Decode(&event)
	if err == nil {
		return event, nil
	}
	var glyph *decode.AlternationGlyphError
	if errors.As(err, &glyph) {
		glyph.Event = name
		return Spec{}, glyph
	}
	return Spec{}, fmt.Errorf("event %q: %w", name, err)
}
