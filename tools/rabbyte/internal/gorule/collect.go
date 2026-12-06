package gorule

import (
	"go/ast"
)

func Collect[T ast.Node](root ast.Node) (matches []T) {
	ast.Inspect(root, func(node ast.Node) bool {
		match, ok := node.(T)
		if ok {
			matches = append(matches, match)
		}
		return true
	})
	return matches
}
