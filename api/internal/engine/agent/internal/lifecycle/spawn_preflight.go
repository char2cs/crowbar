package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type SpawnPreflight struct {
	Record    thread.Record
	MCPOn     bool
	Threads   string
	Selection model.Selection
	Staged    *model.Selection
	Left      bool
}
