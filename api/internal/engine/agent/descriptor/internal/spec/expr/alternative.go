package expr

import (
	"regexp"
	"strings"
)

type Alternative struct {
	path  string
	re    *regexp.Regexp
	group int
	parts []string
	inner string
}

func Path(path string) Alternative {
	return Alternative{path: strings.TrimSpace(path)}
}

func (b Alternative) Source() string {
	return b.path
}

func (b Alternative) Regexp() *regexp.Regexp {
	return b.re
}

func (b Alternative) CaptureGroup() int {
	return b.group
}

func (b Alternative) Parts() []string {
	return b.parts
}

func (b Alternative) Inner() string {
	return b.inner
}
