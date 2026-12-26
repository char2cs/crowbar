package wire

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/decode"
)

const (
	wireRefField  = "in/ask/out"
	DirectionIn   = "in"
	DirectionOut  = "out"
	DirectionAsk  = "ask"
	noWireMessage = "spec: wire ref: a list must name at least one wire method"
)

type Ref []string

func (w *Ref) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		return w.decodeName(node)
	}
	if node.Kind == yaml.SequenceNode {
		return w.decodeNames(node)
	}
	return fmt.Errorf("spec: wire ref: want a string or a list of strings, got %v", node.Kind)
}

func (w *Ref) decodeName(node *yaml.Node) error {
	var name string
	if err := node.Decode(&name); err != nil {
		return fmt.Errorf("spec: wire ref: %w", err)
	}
	if err := decode.RejectGlyph([]string{name}, wireRefField); err != nil {
		return err
	}
	*w = Ref{name}
	return nil
}

func (w *Ref) decodeNames(node *yaml.Node) error {
	var names []string
	if err := node.Decode(&names); err != nil {
		return fmt.Errorf("spec: wire ref: %w", err)
	}
	if len(names) == 0 {
		return errors.New(noWireMessage)
	}
	if err := decode.RejectGlyph(names, wireRefField); err != nil {
		return err
	}
	*w = Ref(names)
	return nil
}

func (w Ref) Names() (out []string) {
	for _, part := range w {
		name := strings.TrimSpace(part)
		if name != "" {
			out = append(out, name)
		}
	}
	return out
}

func (w Ref) Name() string {
	names := w.Names()
	if len(names) == 0 {
		return ""
	}
	return names[0]
}

func (w Ref) Has(wireMethod string) bool {
	return slices.Contains(w.Names(), wireMethod)
}

func (w Ref) Empty() bool {
	return w.Name() == ""
}
