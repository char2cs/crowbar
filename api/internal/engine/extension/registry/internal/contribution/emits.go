package contribution

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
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
	emits []Event,
	err error,
) {
	for _, name := range names {
		event := strings.TrimPrefix(name, id.String()+ownerJoiner)
		schema, failure := r.packages.File(id, eventsDir+event+schemaSuffix)
		if failure != nil {
			return nil, failure
		}
		emits = append(emits, Event{Name: name, Schema: schema})
	}
	return emits, nil
}
