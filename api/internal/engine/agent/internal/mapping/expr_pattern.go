package mapping

import "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"

func capture(
	branch descriptor.ExprAlternative,
	doc map[string]any,
) (
	any,
	bool,
) {
	value, found := walk(doc, branch.Source())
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
