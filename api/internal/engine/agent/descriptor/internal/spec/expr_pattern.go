package spec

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
	ExprAlternative,
	error,
) {
	compiled, err := regexp.Compile(pattern)
	if err != nil {
		return ExprAlternative{}, fmt.Errorf("pattern %q: %w", pattern, err)
	}
	group := compiled.SubexpIndex(patternGroup)
	if group < 0 {
		return ExprAlternative{}, fmt.Errorf("pattern %q: no (?P<%s>...) group", pattern, patternGroup)
	}
	return ExprAlternative{path: strings.TrimSpace(from), re: compiled, group: group}, nil
}
