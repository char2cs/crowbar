package lifecycle

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"

type RunnerLive = thread.LiveTable[RunnerExit]
