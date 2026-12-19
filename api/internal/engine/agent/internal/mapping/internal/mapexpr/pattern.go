package mapexpr

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapwalk"
)

func capture(
	branch descriptor.ExprAlternative,
	doc map[string]any,
) (
	any,
	bool,
) {
	value, found := mapwalk.Walk(doc, branch.Source())
	text, isString := value.(string)
	if !found || !isString {
		return nil, false
	}
	match := branch.Regexp().FindStringSubmatch(text)
	if match == nil {
		return nil, false
	}
	return match[branch.CaptureGroup()], true
}
