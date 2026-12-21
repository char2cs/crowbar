package live

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

type RunnerLive = table.Table[runlive.RunnerExit]
