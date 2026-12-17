package variant

import (
	"fmt"
	"strings"
)

const (
	predicateOpen   = "["
	predicateClose  = "]"
	predicateEquals = "="
	decodeKey       = "@json"
	fieldSeparator  = "."
)

type segment struct {
	key     string
	field   string
	value   string
	selects bool
}

func parseSegment(
	token string,
) segment {
	key, rest, opened := strings.Cut(token, predicateOpen)
	condition, closed := strings.CutSuffix(rest, predicateClose)
	field, value, equals := strings.Cut(condition, predicateEquals)
	predicated := opened && closed
	if !predicated || !equals {
		return segment{key: token}
	}
	return segment{key: key, field: field, value: value, selects: true}
}

func (s segment) step(
	parent any,
) (
	value any,
	found bool,
) {
	if s.key == decodeKey {
		return decodeString(parent)
	}
	value = parent
	if s.key != "" || !s.selects {
		if value, found = child(parent, s.key); !found {
			return nil, false
		}
	}
	if !s.selects {
		return value, true
	}
	return s.pick(value)
}

func (s segment) pick(
	list any,
) (
	element any,
	found bool,
) {
	items, isList := list.([]any)
	if !isList {
		return nil, false
	}
	for _, item := range items {
		fields, isObject := item.(map[string]any)
		if isObject && s.matches(fields) {
			return item, true
		}
	}
	return nil, false
}

func (s segment) matches(
	fields map[string]any,
) bool {
	var current any = fields
	tokens := strings.Split(s.field, fieldSeparator)
	for position, token := range tokens {
		next, found := child(current, token)
		if !found && position < len(tokens)-1 {
			return false
		}
		current = next
	}
	return fmt.Sprint(current) == s.value
}

func decodeString(
	parent any,
) (
	document any,
	found bool,
) {
	text, isText := parent.(string)
	if !isText {
		return nil, false
	}
	document, err := decode([]byte(text))
	return document, err == nil
}
