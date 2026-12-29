package environment

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
)

type Context struct {
	Record          record.Record
	ProviderID      string
	RunnerID        string
	TmpDir          string
	WorkDir         string
	LaunchSessionID string
	RelayID         string
	Tools           bool
	Threads         string
	Conversation    string
	PromptMessage   string
	GapTurns        int
	Resuming        bool
	Selection       selection.Selection
	PermissionVars  map[string]string
	ModelParts      map[string]string
}
