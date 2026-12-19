package read

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

func (r *Reader) toolSources(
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
