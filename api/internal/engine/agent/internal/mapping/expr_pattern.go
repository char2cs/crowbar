package mapping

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
	if compiled.SubexpIndex(patternGroup) < 0 {
		return ExprAlternative{}, fmt.Errorf("pattern %q: no (?P<%s>...) group", pattern, patternGroup)
	}
	return ExprAlternative{path: strings.TrimSpace(from), re: compiled}, nil
}

func (b ExprAlternative) capture(doc map[string]any) (
	any,
	bool,
) {
	value, found := walk(doc, b.path)
	text, isString := value.(string)
	if !found || !isString {
		return nil, false
	}
	match := b.re.FindStringSubmatch(text)
	if match == nil {
		return nil, false
	}
	return match[b.re.SubexpIndex(patternGroup)], true
}
