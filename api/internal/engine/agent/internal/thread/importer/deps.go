package importer

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Deps struct {
	Records   *store.Store
	Placement port.Placement
	Existing  Finder
}
