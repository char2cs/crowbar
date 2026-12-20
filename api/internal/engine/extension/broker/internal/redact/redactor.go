package redact

import (
	"fmt"
	"regexp"
)

type Redactor interface {
	Redact(args []string) (safe []string)
}

func New() (
	masker Redactor,
	err error,
) {
	built := &rules{}
	for _, rule := range secretRules() {
		pattern, compileErr := regexp.Compile(rule[0])
		if compileErr != nil {
			return nil, fmt.Errorf("redact: compile secret pattern: %w", compileErr)
		}
		built.patterns = append(built.patterns, pattern)
		built.replacements = append(built.replacements, rule[1])
	}
	return built, nil
}
