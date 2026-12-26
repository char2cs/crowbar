package catalog

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/set"

type Collection interface {
	Enable(entry set.Entry) error
	Disable(id string)
	Snapshot() Snapshot
}
