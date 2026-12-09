package mapping

import "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"

type inboundHookPayload struct {
	canonical string
	fields    descriptor.FieldMap
	decoded   map[string]any
}

func (p inboundHookPayload) get(name string) string {
	return String(p.decoded, p.fields[name])
}

func mapped(
	table map[string]string,
	value string,
) string {
	if out, ok := table[value]; ok {
		return out
	}
	return value
}
