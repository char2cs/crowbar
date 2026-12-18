package mapvalue

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"
)

const (
	suggestionsField = "suggestions"
	toolNameField    = "tool_name"
)

func EventSuggestions(
	d *descriptor.Descriptor,
	canonical string,
	decoded map[string]any,
) (out []any) {
	event, ok := d.Events[canonical]
	if !ok {
		return nil
	}
	for _, fields := range fieldMaps(event) {
		if offered := List(decoded, fields[suggestionsField]); len(offered) > 0 {
			return offered
		}
	}
	declared := event.ToolSuggestions[mapfield.String(decoded, event.Map[toolNameField])]
	out = make([]any, len(declared))
	for i, suggestion := range declared {
		out[i] = suggestion
	}
	return out
}

func fieldMaps(event descriptor.EventSpec) (maps []descriptor.FieldMap) {
	maps = []descriptor.FieldMap{event.Map}
	for _, block := range []*descriptor.ChannelBlock{event.API, event.Hooks} {
		if block != nil {
			maps = append(maps, block.Map)
		}
	}
	return maps
}
