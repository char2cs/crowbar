package mapping

import (
	"encoding/json"
	"strconv"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	decimalBase   = 10
	float64Bits   = 64
	float32Bits   = 32
	shortestFloat = -1
)

func Scalar(
	doc map[string]any,
	paths descriptor.Expr,
) (
	string,
	bool,
) {
	value, _ := resolve(doc, paths)
	return scalarOf(value)
}

func Captured(
	doc map[string]any,
	paths descriptor.Expr,
) (
	text string,
	literal bool,
	ok bool,
) {
	value, _ := resolve(doc, paths)
	text, ok = scalarOf(value)
	return text, isLiteral(value), ok
}

func isLiteral(value any) bool {
	switch value.(type) {
	case bool, float32, float64, int, int64, json.Number:
		return true
	default:
		return false
	}
}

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
