package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type SpawnContext struct {
	Record          record.Record
	ProviderID      string
	RunnerID        string
	TmpDir          string
	WorkDir         string
	LaunchSessionID string
	RelayID         string
	Threads         string
	Conversation    string
	PromptMessage   string
	GapTurns        int
	Resuming        bool
	Selection       selection.Selection
	PermissionVars  map[string]string
	ModelParts      map[string]string
}
