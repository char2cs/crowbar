package spawnflow

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
)

type SpawnPreflight struct {
	Record    record.Record
	MCPOn     bool
	Threads   string
	Selection selection.Selection
	Staged    *selection.Selection
	Left      bool
}
