package importer

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Deps struct {
	Records   Records
	Placement port.Placement
	Existing  Finder
}
