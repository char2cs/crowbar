package mapexpr

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapwalk"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func decoded(
	branch descriptor.ExprAlternative,
	doc map[string]any,
) (
	any,
	bool,
) {
	value, found := mapwalk.Walk(doc, branch.Source())
	if !found {
		return nil, false
	}
	object, isObject := objectOf(value)
	if !isObject {
		return nil, false
	}
	return mapwalk.Walk(object, branch.Inner())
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
