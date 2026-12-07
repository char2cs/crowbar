package process

import (
	"fmt"
	"regexp"
)

const masked = "***"

func secretRules() (rules [][2]string) {
	return [][2]string{
		{`(?i)(authorization[:=]\s*).+$`, "${1}" + masked},
		{`(?i)([a-z][a-z0-9+.-]*://)[^/\s@]*:[^/\s@]*@`, "${1}" + masked + "@"},
		{`(?i)((?:token|password|passwd|secret|api-?key)[=:])\S+`, "${1}" + masked},
		{`\b(?:gh[pousr]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|glpat-[A-Za-z0-9_-]{20,}|xox[baprs]-[A-Za-z0-9-]{10,}|sk-[A-Za-z0-9]{20,})`, masked},
	}
}

type processRedactor struct {
	patterns     []*regexp.Regexp
	replacements []string
}

func newRedactor() (
	redactor processRedactor,
	err error,
) {
	for _, rule := range secretRules() {
		pattern, compileErr := regexp.Compile(rule[0])
		if compileErr != nil {
			return processRedactor{}, fmt.Errorf("process: compile secret pattern: %w", compileErr)
		}
		redactor.patterns = append(redactor.patterns, pattern)
		redactor.replacements = append(redactor.replacements, rule[1])
	}
	return redactor, nil
}

func (r processRedactor) redact(
	args []string,
) (
	safe []string,
) {
	safe = make([]string, len(args))
	for index, arg := range args {
		safe[index] = r.mask(arg)
	}
	return safe
}

func (r processRedactor) mask(
	arg string,
) (
	safe string,
) {
	safe = arg
	for index, pattern := range r.patterns {
		safe = pattern.ReplaceAllString(safe, r.replacements[index])
	}
	return safe
}
