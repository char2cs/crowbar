package importer

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/placement"
)

type Deps struct {
	Records   Records
	Placement placement.Placer
	Existing  Finder
}
