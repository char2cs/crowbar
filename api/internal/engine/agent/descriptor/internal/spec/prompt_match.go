package spec

import (
	"fmt"
	"regexp"
	"strings"
)

const anchorPrefix = "^"

type PromptMatch struct {
	re *regexp.Regexp
}

func (m *PromptMatch) UnmarshalYAML(unmarshal func(any) error) error {
	var source string
	if err := unmarshal(&source); err != nil {
		return err
	}
	re, err := regexp.Compile(source)
	if err != nil {
		return fmt.Errorf("match %q: %w", source, err)
	}
	m.re = re
	return nil
}

func (m *PromptMatch) Anchored() bool {
	return m != nil && m.re != nil && strings.HasPrefix(m.re.String(), anchorPrefix)
}

func (m *PromptMatch) Matches(text string) bool {
	return m != nil && m.re != nil && m.re.MatchString(text)
}
