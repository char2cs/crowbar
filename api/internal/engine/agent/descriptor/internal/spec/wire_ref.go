package spec

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	wireRefField  = "in/ask/out"
	directionIn   = "in"
	directionOut  = "out"
	directionAsk  = "ask"
	noWireMessage = "spec: wire ref: a list must name at least one wire method"
)

type WireRef []string

func (w *WireRef) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		return w.decodeName(node)
	}
	if node.Kind == yaml.SequenceNode {
		return w.decodeNames(node)
	}
	return fmt.Errorf("spec: wire ref: want a string or a list of strings, got %v", node.Kind)
}

func (w *WireRef) decodeName(node *yaml.Node) error {
	var name string
	if err := node.Decode(&name); err != nil {
		return fmt.Errorf("spec: wire ref: %w", err)
	}
	if err := rejectGlyph([]string{name}, wireRefField); err != nil {
		return err
	}
	*w = WireRef{name}
	return nil
}

func (w *WireRef) decodeNames(node *yaml.Node) error {
	var names []string
	if err := node.Decode(&names); err != nil {
		return fmt.Errorf("spec: wire ref: %w", err)
	}
	if len(names) == 0 {
		return errors.New(noWireMessage)
	}
	if err := rejectGlyph(names, wireRefField); err != nil {
		return err
	}
	*w = WireRef(names)
	return nil
}

func (w WireRef) Names() (out []string) {
	for _, part := range w {
		name := strings.TrimSpace(part)
		if name != "" {
			out = append(out, name)
		}
	}
	return out
}

func (w WireRef) Name() string {
	names := w.Names()
	if len(names) == 0 {
		return ""
	}
	return names[0]
}

func (w WireRef) Has(wireMethod string) bool {
	return slices.Contains(w.Names(), wireMethod)
}

func (w WireRef) Empty() bool {
	return w.Name() == ""
}
