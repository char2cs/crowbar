package vocabulary

import (
	_ "embed"
	"fmt"

	"gopkg.in/yaml.v3"
)

//go:embed vocabulary.yaml
var vocabularyYAML []byte

func Load() (
	v Set,
	err error,
) {
	return LoadVocabulary(vocabularyYAML)
}

func LoadVocabulary(raw []byte) (
	v Set,
	err error,
) {
	v, err = parseVocabulary(raw)
	if err != nil {
		return Set{}, err
	}
	if err := checkVocabulary(v); err != nil {
		return Set{}, err
	}
	return v, nil
}

func parseVocabulary(raw []byte) (
	v Set,
	err error,
) {
	err = yaml.Unmarshal(raw, &v)
	if err != nil {
		return Set{}, fmt.Errorf("schema: vocabulary: %w", err)
	}
	return v, nil
}

func checkVocabulary(v Set) error {
	if len(v.Events) == 0 {
		return fmt.Errorf("schema: vocabulary declares no events")
	}
	for name, rule := range v.Events {
		if err := checkDirection(name, rule); err != nil {
			return err
		}
	}
	return nil
}

func checkDirection(
	name string,
	rule EventRule,
) error {
	switch rule.Direction {
	case "in", "out", "ask":
		return nil
	default:
		return fmt.Errorf(
			"schema: event %q has direction %q, want in|out|ask", name, rule.Direction,
		)
	}
}
