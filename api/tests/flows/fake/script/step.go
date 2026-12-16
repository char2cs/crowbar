package script

import (
	"bytes"
	"errors"
	"fmt"

	"gopkg.in/yaml.v3"
)

const (
	keyDo     = "do"
	keyOn     = "on"
	pairWidth = 2
)

var ErrNotMapping = errors.New("script: step is not a mapping")

type Step struct {
	Kind   Kind
	Action Action
	On     string
}

func (s *Step) UnmarshalYAML(node *yaml.Node) error {
	kind, on, rest, err := splitKind(node)
	if err != nil {
		return err
	}
	action, err := kind.payload()
	if err != nil {
		return err
	}
	s.Kind = kind
	s.Action = action
	s.On = on
	if action == nil {
		return decodeStrict(rest, &struct{}{})
	}
	return decodeStrict(rest, action)
}

func (s Step) Validate() error {
	if s.Action == nil {
		return nil
	}
	if err := s.Action.Validate(); err != nil {
		return fmt.Errorf("validate step %s: %w", string(s.Kind), err)
	}
	return nil
}

func splitKind(node *yaml.Node) (
	kind Kind,
	on string,
	rest *yaml.Node,
	err error,
) {
	if node.Kind != yaml.MappingNode {
		return "", "", nil, ErrNotMapping
	}
	rest = &yaml.Node{Kind: yaml.MappingNode, Tag: node.Tag}
	for index := 0; index+1 < len(node.Content); index += pairWidth {
		key, value := node.Content[index], node.Content[index+1]
		if key.Value == keyDo {
			kind = Kind(value.Value)
			continue
		}
		if key.Value == keyOn {
			on = value.Value
			continue
		}
		rest.Content = append(rest.Content, key, value)
	}
	if kind == "" {
		return "", "", nil, fmt.Errorf("read step: %q: %w", keyDo, ErrMissingField)
	}
	return kind, on, rest, nil
}

func decodeStrict(
	node *yaml.Node,
	target any,
) error {
	data, err := yaml.Marshal(node)
	if err != nil {
		return fmt.Errorf("decode step: %w", err)
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err = decoder.Decode(target); err != nil {
		return fmt.Errorf("decode step: %w", err)
	}
	return nil
}
