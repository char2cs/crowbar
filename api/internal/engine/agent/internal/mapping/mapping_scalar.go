package mapping

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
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
