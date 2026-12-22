package read

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

const (
	eventsDir    = "events/"
	schemaSuffix = ".schema.json"
	ownerJoiner  = "."
)

func (r *manifestLoader) emits(
	id extension.ID,
	names []string,
) (
	emits []interop.Event,
	err error,
) {
	for _, name := range names {
		event := strings.TrimPrefix(name, id.String()+ownerJoiner)
		schema, failure := r.packages.File(id, eventsDir+event+schemaSuffix)
		if failure != nil {
			return nil, failure
		}
		emits = append(emits, interop.Event{Name: name, Schema: schema})
	}
	return emits, nil
}

func (r *manifestLoader) toolSources(
	id extension.ID,
	declared []manifest.Tool,
) (
	sources []tool.Source,
	err error,
) {
	for _, item := range declared {
		schema, failure := r.packages.File(id, item.Schema)
		if failure != nil {
			return nil, failure
		}
		sources = append(sources, tool.Source{
			Name:        item.Name,
			Description: item.Description,
			Schema:      schema,
			ReadOnly:    item.ReadOnly,
		})
	}
	return sources, nil
}
