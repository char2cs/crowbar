package mapvalue

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func List(
	doc map[string]any,
	paths descriptor.Expr,
) []any {
	value, _ := mapfield.Resolve(doc, paths)
	items, _ := value.([]any)
	return items
}

func Objects(
	doc map[string]any,
	paths descriptor.Expr,
) (out []map[string]any) {
	value, _ := mapfield.Resolve(doc, paths)
	items, isArray := value.([]any)
	if !isArray {
		return nil
	}
	out = make([]map[string]any, 0, len(items))
	for _, item := range items {
		if object, isObject := item.(map[string]any); isObject {
			out = append(out, object)
		}
	}
	return out
}

func Strings(
	doc map[string]any,
	paths descriptor.Expr,
) (out []string) {
	value, _ := mapfield.Resolve(doc, paths)
	items, isArray := value.([]any)
	if !isArray {
		return nil
	}
	out = make([]string, 0, len(items))
	for _, item := range items {
		if text, isString := item.(string); isString {
			out = append(out, text)
		}
	}
	return out
}

func Object(
	doc map[string]any,
	paths descriptor.Expr,
) map[string]any {
	value, _ := mapfield.Resolve(doc, paths)
	object, _ := value.(map[string]any)
	return object
}

func JSON(
	doc map[string]any,
	paths descriptor.Expr,
) []byte {
	value, _ := mapfield.Resolve(doc, paths)
	if value == nil {
		return nil
	}
	if text, isString := value.(string); isString {
		return textBytes(text)
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	return encoded
}

func textBytes(text string) []byte {
	if text == "" {
		return nil
	}
	return []byte(text)
}
