package process

import (
	"regexp"
)

const (
	csiPattern   = `\x1b\[[0-9;?<>=]*[ -/]*[@-~]`
	oscPattern   = `\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)`
	escPattern   = `\x1b[()*+][A-Za-z0-9]|\x1b[=>78DEHMc]`
	spacePattern = `[ \t\r]+`
)

type screenFilter struct {
	csi   *regexp.Regexp
	osc   *regexp.Regexp
	esc   *regexp.Regexp
	space *regexp.Regexp
}

func newScreenFilter() screenFilter {
	return screenFilter{
		csi:   regexp.MustCompile(csiPattern),
		osc:   regexp.MustCompile(oscPattern),
		esc:   regexp.MustCompile(escPattern),
		space: regexp.MustCompile(spacePattern),
	}
}

func (f screenFilter) text(raw string) string {
	text := f.osc.ReplaceAllString(raw, "")
	text = f.csi.ReplaceAllString(text, " ")
	text = f.esc.ReplaceAllString(text, "")
	return f.space.ReplaceAllString(text, " ")
}
