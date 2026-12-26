package inject

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

type Step struct {
	Verb string
	Args map[string]any
}

func (s *Step) UnmarshalYAML(value *yaml.Node) error {
	var verbs map[string]map[string]any
	if err := value.Decode(&verbs); err != nil {
		return fmt.Errorf("spec: inject step decode: %w", err)
	}
	if len(verbs) != 1 {
		return fmt.Errorf("spec: inject step must have exactly one verb, got %d", len(verbs))
	}
	for verb, args := range verbs {
		s.Verb = verb
		s.Args = args
	}
	return nil
}
