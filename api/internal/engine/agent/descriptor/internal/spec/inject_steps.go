package spec

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

type InjectSteps []InjectStep

func (s *InjectSteps) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.SequenceNode {
		if err := node.Decode((*[]InjectStep)(s)); err != nil {
			return fmt.Errorf("spec: inject steps decode: %w", err)
		}
		return nil
	}
	steps := make(InjectSteps, len(node.Content))
	for i, item := range node.Content {
		if err := steps[i].UnmarshalYAML(item); err != nil {
			return fmt.Errorf("spec: inject step %d: %w", i, err)
		}
	}
	*s = steps
	return nil
}
