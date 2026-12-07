package spec

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"

func (d *Descriptor) EventSuggestions(
	canonical string,
	decoded map[string]any,
) (out []any) {
	event, ok := d.Events[canonical]
	if !ok {
		return nil
	}
	for _, fields := range event.fieldMaps() {
		if offered := mapping.List(decoded, fields["suggestions"]); len(offered) > 0 {
			return offered
		}
	}
	declared := event.ToolSuggestions[mapping.String(decoded, event.Map["tool_name"])]
	out = make([]any, len(declared))
	for i, suggestion := range declared {
		out[i] = suggestion
	}
	return out
}

func (e EventSpec) fieldMaps() (maps []FieldMap) {
	maps = []FieldMap{e.Map}
	for _, block := range []*ChannelBlock{e.API, e.Hooks} {
		if block != nil {
			maps = append(maps, block.Map)
		}
	}
	return maps
}
