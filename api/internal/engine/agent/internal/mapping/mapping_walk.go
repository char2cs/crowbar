package mapping

import (
	"encoding/json"
	"strconv"
	"strings"
)

const (
	pathSeparator = "."
	openBracket   = '['
	closeBracket  = "]"
	equalsSign    = "="
)

func walk(
	doc map[string]any,
	path string,
) (
	any,
	bool,
) {
	if path == "" {
		return nil, false
	}
	if value, ok := doc[path]; ok {
		return value, true
	}
	var current any = doc
	for _, segment := range strings.Split(path, pathSeparator) {
		name, pick, isSelector := parseSelector(segment)
		object, isObject := current.(map[string]any)
		if !isObject {
			return nil, false
		}
		next, present := object[name]
		if !present {
			return nil, false
		}
		if !isSelector {
			current = next
			continue
		}
		picked, ok := pick(next, object)
		if !ok {
			return nil, false
		}
		current = picked
	}
	return current, true
}

func parseSelector(
	segment string,
) (
	name string,
	pick mappingSelector,
	isSelector bool,
) {
	open := strings.IndexByte(segment, openBracket)
	if open <= 0 || !strings.HasSuffix(segment, closeBracket) {
		return segment, nil, false
	}
	name = segment[:open]
	inner := segment[open+1 : len(segment)-1]
	field, want, hasEquals := strings.Cut(inner, equalsSign)
	if hasEquals && field != "" {
		return name, fieldPick(field, want), true
	}
	if inner == "" || hasEquals {
		return segment, nil, false
	}
	if isIndex(inner) {
		return name, indexPick(inner), true
	}
	return name, keyPick(inner), true
}

func fieldPick(
	field string,
	want string,
) mappingSelector {
	return func(
		next any,
		_ map[string]any,
	) (
		any,
		bool,
	) {
		return selectByField(next, field, want)
	}
}

func indexPick(indexText string) mappingSelector {
	return func(
		next any,
		_ map[string]any,
	) (
		any,
		bool,
	) {
		return selectByIndex(next, indexText)
	}
}

func keyPick(keyPath string) mappingSelector {
	return func(
		next any,
		sibling map[string]any,
	) (
		any,
		bool,
	) {
		return selectByKey(next, sibling, keyPath)
	}
}

func isIndex(text string) bool {
	return strings.IndexFunc(text, isNotDigit) < 0
}

func isNotDigit(char rune) bool {
	return char < '0' || char > '9'
}

func selectByField(
	list any,
	field string,
	want string,
) (
	any,
	bool,
) {
	items, isArray := list.([]any)
	if !isArray {
		return nil, false
	}
	for _, item := range items {
		object, isObject := item.(map[string]any)
		if !isObject {
			continue
		}
		if got, ok := scalarOf(object[field]); ok && got == want {
			return object, true
		}
	}
	return nil, false
}

func selectByIndex(
	list any,
	indexText string,
) (
	any,
	bool,
) {
	items, isArray := list.([]any)
	if !isArray {
		return nil, false
	}
	index, err := strconv.Atoi(indexText)
	if err != nil {
		return nil, false
	}
	if index < 0 || index >= len(items) {
		return nil, false
	}
	return items[index], true
}

func selectByKey(
	target any,
	sibling map[string]any,
	keyPath string,
) (
	any,
	bool,
) {
	object, isObject := target.(map[string]any)
	if !isObject {
		return nil, false
	}
	resolved, ok := walk(sibling, keyPath)
	if !ok {
		return nil, false
	}
	key, ok := scalarOf(resolved)
	if !ok {
		return nil, false
	}
	value, present := object[key]
	return value, present
}

const (
	decimalBase   = 10
	float64Bits   = 64
	float32Bits   = 32
	shortestFloat = -1
)

func scalarOf(value any) (
	string,
	bool,
) {
	switch typed := value.(type) {
	case nil:
		return "", false
	case string:
		return typed, true
	case bool:
		return strconv.FormatBool(typed), true
	case float64:
		return strconv.FormatFloat(typed, 'f', shortestFloat, float64Bits), true
	case float32:
		return strconv.FormatFloat(float64(typed), 'f', shortestFloat, float32Bits), true
	case int:
		return strconv.Itoa(typed), true
	case int64:
		return strconv.FormatInt(typed, decimalBase), true
	case json.Number:
		return typed.String(), true
	default:
		return "", false
	}
}
