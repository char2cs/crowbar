package inject

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

type Steps []Step

func (s *Steps) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.SequenceNode {
		if err := node.Decode((*[]Step)(s)); err != nil {
			return fmt.Errorf("spec: inject steps decode: %w", err)
		}
		return nil
	}
	steps := make(Steps, len(node.Content))
	for i, item := range node.Content {
		if err := steps[i].UnmarshalYAML(item); err != nil {
			return fmt.Errorf("spec: inject step %d: %w", i, err)
		}
	}
	*s = steps
	return nil
}
