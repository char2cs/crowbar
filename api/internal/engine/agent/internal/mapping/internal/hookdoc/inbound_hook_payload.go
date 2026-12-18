package hookdoc

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"
)

type InboundHookPayload struct {
	Canonical string
	Fields    descriptor.FieldMap
	Decoded   map[string]any
}

func (p InboundHookPayload) Get(name string) string {
	return mapfield.String(p.Decoded, p.Fields[name])
}

func Mapped(
	table map[string]string,
	value string,
) string {
	if out, ok := table[value]; ok {
		return out
	}
	return value
}
