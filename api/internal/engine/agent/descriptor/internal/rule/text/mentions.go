package text

import (
	"maps"
	"slices"
	"strings"
)

func Mentions(
	node any,
	placeholder string,
) bool {
	switch v := node.(type) {
	case string:
		return strings.Contains(v, placeholder)
	case map[string]any:
		return anyMentions(slices.Collect(maps.Values(v)), placeholder)
	case []any:
		return anyMentions(v, placeholder)
	}
	return false
}

func anyMentions(
	children []any,
	placeholder string,
) bool {
	return slices.ContainsFunc(children, func(child any) bool {
		return Mentions(child, placeholder)
	})
}
