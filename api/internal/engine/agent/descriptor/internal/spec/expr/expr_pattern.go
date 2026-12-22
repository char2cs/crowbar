package expr

import (
	"fmt"
	"regexp"
	"strings"
)

const patternGroup = "v"

func Pattern(
	from string,
	pattern string,
) (
	Alternative,
	error,
) {
	compiled, err := regexp.Compile(pattern)
	if err != nil {
		return Alternative{}, fmt.Errorf("pattern %q: %w", pattern, err)
	}
	group := compiled.SubexpIndex(patternGroup)
	if group < 0 {
		return Alternative{}, fmt.Errorf("pattern %q: no (?P<%s>...) group", pattern, patternGroup)
	}
	return Alternative{path: strings.TrimSpace(from), re: compiled, group: group}, nil
}
