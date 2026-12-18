package mapping

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/tool"
)

func buildLocations(
	locations *descriptor.LocationsSpec,
	decoded map[string]any,
) (out []tool.Location) {
	undeclared := locations == nil || locations.Items == "" || locations.Path == ""
	if undeclared {
		return nil
	}
	rows := Objects(decoded, descriptor.Paths(locations.Items))
	out = make([]tool.Location, 0, len(rows))
	for _, row := range rows {
		path := String(row, descriptor.Paths(locations.Path))
		if path == "" {
			continue
		}
		line, _ := Int(row, descriptor.Paths(locations.Line))
		out = append(out, tool.Location{Path: path, Line: line})
	}
	return out
}
