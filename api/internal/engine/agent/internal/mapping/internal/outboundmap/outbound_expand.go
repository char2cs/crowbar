package outboundmap

import (
	"encoding/json"
	"strings"
)

func ExpandTree(
	node any,
	values map[string]string,
	literals OutboundLiterals,
) any {
	switch typed := node.(type) {
	case string:
		return expandText(typed, values, literals)
	case map[string]any:
		return expandObject(typed, values, literals)
	case []any:
		return expandList(typed, values, literals)
	default:
		return typed
	}
}

func expandText(
	text string,
	values map[string]string,
	literals OutboundLiterals,
) any {
	name, whole := wholePlaceholder(text)
	if whole && literals.Captured(name, values) {
		return json.RawMessage(values[name])
	}
	return Substitute(text, values)
}

func expandObject(
	object map[string]any,
	values map[string]string,
	literals OutboundLiterals,
) (
	out map[string]any,
) {
	out = make(map[string]any, len(object))
	for key, value := range object {
		out[key] = ExpandTree(value, values, literals)
	}
	return out
}

func expandList(
	list []any,
	values map[string]string,
	literals OutboundLiterals,
) (
	out []any,
) {
	out = make([]any, len(list))
	for index, value := range list {
		out[index] = ExpandTree(value, values, literals)
	}
	return out
}

func wholePlaceholder(text string) (
	name string,
	whole bool,
) {
	inner, opened := strings.CutPrefix(text, placeholderOpen)
	if !opened {
		return "", false
	}
	name, closed := strings.CutSuffix(inner, placeholderClose)
	return name, closed && !strings.ContainsAny(name, placeholderOpen+placeholderClose)
}
