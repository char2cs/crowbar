package handoff

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placements"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
)

type Sources struct {
	Records    workspace.Records
	Placements placements.Placements
	Ledger     handoffrecord.Ledger
	Store      Store
}
