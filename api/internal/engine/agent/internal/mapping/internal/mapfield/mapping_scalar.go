package mapfield

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapwalk"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func Scalar(
	doc map[string]any,
	paths descriptor.Expr,
) (
	string,
	bool,
) {
	value, _ := Resolve(doc, paths)
	return mapwalk.ScalarOf(value)
}

func Captured(
	doc map[string]any,
	paths descriptor.Expr,
) (
	text string,
	literal bool,
	ok bool,
) {
	value, _ := Resolve(doc, paths)
	text, ok = mapwalk.ScalarOf(value)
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
