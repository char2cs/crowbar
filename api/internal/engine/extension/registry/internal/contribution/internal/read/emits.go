package read

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/interop"
)

const (
	eventsDir    = "events/"
	schemaSuffix = ".schema.json"
	ownerJoiner  = "."
)

func (r *Reader) emits(
	id domain.ExtensionID,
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
