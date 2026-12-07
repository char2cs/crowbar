package mapping

import (
	"regexp"
	"strings"
)

type ExprAlternative struct {
	path  string
	re    *regexp.Regexp
	parts []string
	inner string
}

func Path(path string) ExprAlternative {
	return ExprAlternative{path: strings.TrimSpace(path)}
}

func (b ExprAlternative) read(doc map[string]any) (
	any,
	bool,
) {
	switch {
	case b.re != nil:
		return b.capture(doc)
	case b.parts != nil:
		return b.joined(doc)
	case b.inner != "":
		return b.decoded(doc)
	}
	return walk(doc, b.path)
}
