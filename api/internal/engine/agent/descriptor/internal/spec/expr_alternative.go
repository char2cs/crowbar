package spec

import (
	"regexp"
	"strings"
)

type ExprAlternative struct {
	path  string
	re    *regexp.Regexp
	group int
	parts []string
	inner string
}

func Path(path string) ExprAlternative {
	return ExprAlternative{path: strings.TrimSpace(path)}
}

func (b ExprAlternative) Source() string {
	return b.path
}

func (b ExprAlternative) Regexp() *regexp.Regexp {
	return b.re
}

func (b ExprAlternative) CaptureGroup() int {
	return b.group
}

func (b ExprAlternative) Parts() []string {
	return b.parts
}

func (b ExprAlternative) Inner() string {
	return b.inner
}
