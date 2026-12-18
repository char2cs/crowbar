package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

type RunnerLive = table.Table[RunnerExit]
