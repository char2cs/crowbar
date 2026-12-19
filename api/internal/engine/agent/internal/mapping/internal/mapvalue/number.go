package mapvalue

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func Int(
	doc map[string]any,
	paths descriptor.Expr,
) (
	int,
	bool,
) {
	number, ok := Float(doc, paths)
	if !ok {
		return 0, false
	}
	return int(number), true
}

func Float(
	doc map[string]any,
	paths descriptor.Expr,
) (
	float64,
	bool,
) {
	value, _ := mapfield.Resolve(doc, paths)
	return floatOf(value)
}

func floatOf(value any) (
	float64,
	bool,
) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case json.Number:
		number, err := typed.Float64()
		if err != nil {
			return 0, false
		}
		return number, true
	default:
		return 0, false
	}
}
