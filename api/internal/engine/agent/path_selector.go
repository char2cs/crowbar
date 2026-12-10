package agent

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"

type pathSelector struct {
	selectPath func(values []any, path string) []any
	field      func(row map[string]any, path string) any
}

func newPathSelector() pathSelector {
	return pathSelector{selectPath: mapping.Select, field: mapping.Field}
}

func (p pathSelector) Select(
	values []any,
	path string,
) []any {
	return p.selectPath(values, path)
}

func (p pathSelector) Field(
	row map[string]any,
	path string,
) any {
	return p.field(row, path)
}
