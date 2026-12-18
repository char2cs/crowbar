package toolmap

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapvalue"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func buildLocations(
	locations *descriptor.LocationsSpec,
	decoded map[string]any,
) (out []model.ToolLocation) {
	undeclared := locations == nil || locations.Items == "" || locations.Path == ""
	if undeclared {
		return nil
	}
	rows := mapvalue.Objects(decoded, descriptor.Paths(locations.Items))
	out = make([]model.ToolLocation, 0, len(rows))
	for _, row := range rows {
		path := mapfield.String(row, descriptor.Paths(locations.Path))
		if path == "" {
			continue
		}
		line, _ := mapvalue.Int(row, descriptor.Paths(locations.Line))
		out = append(out, model.ToolLocation{Path: path, Line: line})
	}
	return out
}
