package capture

import (
	"regexp"
	"strings"
)

func LiteralSections(
	text string,
	start string,
	end string,
) (
	sections []string,
) {
	sections = []string{}
	for {
		startAt := strings.Index(text, start)
		if startAt < 0 {
			return sections
		}
		text = text[startAt+len(start):]
		endAt := strings.Index(text, end)
		if endAt < 0 {
			return sections
		}
		sections = append(sections, text[:endAt])
		text = text[endAt+len(end):]
	}
}

func NamedCaptures(
	re *regexp.Regexp,
	match []string,
) (
	out map[string]string,
) {
	out = make(map[string]string, len(match))
	for i, name := range re.SubexpNames() {
		inRange := i > 0 && i < len(match)
		if inRange && name != "" {
			out[name] = match[i]
		}
	}
	return out
}

func NamedCapturesBytes(
	re *regexp.Regexp,
	match [][]byte,
) (
	out map[string]string,
) {
	strs := make([]string, len(match))
	for i, m := range match {
		strs[i] = string(m)
	}
	return NamedCaptures(re, strs)
}
