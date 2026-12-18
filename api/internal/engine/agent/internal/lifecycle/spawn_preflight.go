package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type SpawnPreflight struct {
	Record    thread.Record
	MCPOn     bool
	Threads   string
	Selection selection.Selection
	Staged    *selection.Selection
	Left      bool
}
