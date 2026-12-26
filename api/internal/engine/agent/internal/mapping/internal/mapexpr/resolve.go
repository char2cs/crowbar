package mapexpr

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func Resolve(
	doc map[string]any,
	paths descriptor.Expr,
) (
	value any,
	found bool,
) {
	if len(paths) == 1 {
		return Read(paths[0], doc)
	}
	for _, branch := range paths {
		candidate, ok := Read(branch, doc)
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
