package toolmap

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"
)

func buildLocations(
	locations *descriptor.LocationsSpec,
	source payload.Payload[descriptor.Expr],
) (out []tool.Location) {
	undeclared := locations == nil || locations.Items == "" || locations.Path == ""
	if undeclared {
		return nil
	}
	rows := source.Objects(descriptor.Paths(locations.Items))
	out = make([]tool.Location, 0, len(rows))
	for _, row := range rows {
		path := source.Over(row).String(descriptor.Paths(locations.Path))
		if path == "" {
			continue
		}
		line, _ := source.Over(row).Int(descriptor.Paths(locations.Line))
		out = append(out, tool.Location{Path: path, Line: line})
	}
	return out
}
