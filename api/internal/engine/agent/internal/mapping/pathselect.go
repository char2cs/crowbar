package mapping

import "strings"

const arrayExpansion = "[]"

func Select(
	values []any,
	path string,
) []any {
	current := values
	for _, segment := range strings.Split(path, pathSeparator) {
		if segment == "" {
			return nil
		}
		current = expandSegment(current, segment)
	}
	return current
}

func expandSegment(
	values []any,
	segment string,
) (next []any) {
	expandArray := strings.HasSuffix(segment, arrayExpansion)
	key := strings.TrimSuffix(segment, arrayExpansion)
	next = make([]any, 0, len(values))
	for _, value := range values {
		selected, ok := descend(value, key)
		if !ok {
			continue
		}
		if !expandArray {
			next = append(next, selected)
			continue
		}
		if array, isArray := selected.([]any); isArray {
			next = append(next, array...)
		}
	}
	return next
}

func descend(
	value any,
	key string,
) (
	any,
	bool,
) {
	if key == "" {
		return value, true
	}
	object, isObject := value.(map[string]any)
	if !isObject {
		return nil, false
	}
	selected, present := object[key]
	return selected, present
}

func Field(
	row map[string]any,
	path string,
) (current any) {
	current = row
	for _, part := range strings.Split(path, pathSeparator) {
		object, ok := current.(map[string]any)
		if !ok {
			return nil
		}
		current, ok = object[part]
		if !ok {
			return nil
		}
	}
	return current
}
