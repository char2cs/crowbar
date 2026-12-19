package mapfield

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapexpr"
)

func Resolve(
	doc map[string]any,
	paths descriptor.Expr,
) (
	value any,
	found bool,
) {
	if len(paths) == 1 {
		return mapexpr.Read(paths[0], doc)
	}
	for _, branch := range paths {
		candidate, ok := mapexpr.Read(branch, doc)
		if !ok {
			continue
		}
		if !isEmpty(candidate) {
			return candidate, true
		}
		if !found {
			value, found = candidate, true
		}
	}
	return value, found
}

func isEmpty(value any) bool {
	switch typed := value.(type) {
	case nil:
		return true
	case string:
		return typed == ""
	default:
		return false
	}
}

func Present(
	doc map[string]any,
	paths descriptor.Expr,
) bool {
	_, found := Resolve(doc, paths)
	return found
}

func IsNull(
	doc map[string]any,
	paths descriptor.Expr,
) bool {
	value, found := Resolve(doc, paths)
	return found && value == nil
}

func String(
	doc map[string]any,
	paths descriptor.Expr,
) string {
	value, _ := Resolve(doc, paths)
	text, _ := value.(string)
	return text
}

func Bool(
	doc map[string]any,
	paths descriptor.Expr,
) (
	bool,
	bool,
) {
	value, _ := Resolve(doc, paths)
	flag, isBool := value.(bool)
	return flag, isBool
}
