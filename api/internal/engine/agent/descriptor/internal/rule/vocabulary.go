package rule

import (
	"fmt"
	"sort"
)

type Vocabulary struct {
	Version int                  `yaml:"version"`
	Events  map[string]EventRule `yaml:"events"`
}

func (v Vocabulary) Validate(
	providerID string,
	events map[string]map[string][]string,
) error {
	for _, name := range sortedKeys(events) {
		rule, ok := v.Events[name]
		if !ok {
			return fmt.Errorf("%s: unknown event %q: the vocabulary is closed", providerID, name)
		}
		if err := rule.checkFields(providerID, name, events[name]); err != nil {
			return err
		}
	}
	return nil
}

func sortedKeys[V any](m map[string]V) (out []string) {
	out = make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
