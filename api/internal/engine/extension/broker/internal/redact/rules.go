package redact

import "regexp"

const masked = "***"

type rules struct {
	patterns     []*regexp.Regexp
	replacements []string
}

func secretRules() (rules [][2]string) {
	return [][2]string{
		{`(?i)(authorization[:=]\s*).+$`, "${1}" + masked},
		{`(?i)([a-z][a-z0-9+.-]*://)[^/\s@]*:[^/\s@]*@`, "${1}" + masked + "@"},
		{`(?i)((?:token|password|passwd|secret|api-?key)[=:])\S+`, "${1}" + masked},
		{`\b(?:gh[pousr]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|glpat-[A-Za-z0-9_-]{20,}|xox[baprs]-[A-Za-z0-9-]{10,}|sk-[A-Za-z0-9]{20,})`, masked},
	}
}

func (r *rules) Redact(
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

func (r *rules) mask(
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
