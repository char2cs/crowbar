package rule

import (
	_ "embed"
	"fmt"

	"gopkg.in/yaml.v3"
)

//go:embed vocabulary.yaml
var vocabularyYAML []byte

func Load() (
	v Vocabulary,
	err error,
) {
	return LoadVocabulary(vocabularyYAML)
}

func LoadVocabulary(raw []byte) (
	v Vocabulary,
	err error,
) {
	v, err = parseVocabulary(raw)
	if err != nil {
		return Vocabulary{}, err
	}
	if err := checkVocabulary(v); err != nil {
		return Vocabulary{}, err
	}
	return v, nil
}

func parseVocabulary(raw []byte) (
	v Vocabulary,
	err error,
) {
	err = yaml.Unmarshal(raw, &v)
	if err != nil {
		return Vocabulary{}, fmt.Errorf("schema: vocabulary: %w", err)
	}
	return v, nil
}

func checkVocabulary(v Vocabulary) error {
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
