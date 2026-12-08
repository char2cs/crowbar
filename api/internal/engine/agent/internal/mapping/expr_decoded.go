package mapping

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func decoded(
	branch descriptor.ExprAlternative,
	doc map[string]any,
) (
	any,
	bool,
) {
	value, found := walk(doc, branch.Source())
	if !found {
		return nil, false
	}
	object, isObject := objectOf(value)
	if !isObject {
		return nil, false
	}
	return walk(object, branch.Inner())
}

func objectOf(value any) (
	object map[string]any,
	isObject bool,
) {
	text, isString := value.(string)
	if !isString {
		object, isObject = value.(map[string]any)
		return object, isObject
	}
	if json.Unmarshal([]byte(text), &object) != nil {
		return nil, false
	}
	return object, true
}
