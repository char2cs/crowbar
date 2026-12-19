package enabled

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

type Contributions struct {
	catalog *contribution.Catalog
}

func New(
	catalog *contribution.Catalog,
) *Contributions {
	return &Contributions{catalog: catalog}
}

func (e *Contributions) find(
	id string,
) (
	held contribution.Entry,
	found bool,
) {
	for _, entry := range e.catalog.Snapshot().Entries {
		if entry.ID == id {
			return entry, true
		}
	}
	return held, false
}
