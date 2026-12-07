package mapping

import (
	"encoding/json"
	"strings"
)

func Decoded(
	path string,
	inner string,
) ExprAlternative {
	return ExprAlternative{path: strings.TrimSpace(path), inner: strings.TrimSpace(inner)}
}

func (b ExprAlternative) decoded(doc map[string]any) (
	any,
	bool,
) {
	value, found := walk(doc, b.path)
	if !found {
		return nil, false
	}
	object, isObject := objectOf(value)
	if !isObject {
		return nil, false
	}
	return walk(object, b.inner)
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
