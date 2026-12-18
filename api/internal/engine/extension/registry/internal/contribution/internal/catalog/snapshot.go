package catalog

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/set"
)

type Snapshot struct {
	Revision uint64
	Entries  []set.Entry
}
