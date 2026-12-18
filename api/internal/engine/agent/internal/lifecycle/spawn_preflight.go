package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type SpawnPreflight struct {
	Record    record.Record
	MCPOn     bool
	Threads   string
	Selection selection.Selection
	Staged    *selection.Selection
	Left      bool
}
