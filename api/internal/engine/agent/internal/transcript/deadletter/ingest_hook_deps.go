package deadletter

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/hookdep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type IngestHookDeps struct {
	Runners     port.RunnerLookup
	Agents      port.HookAgents
	Turns       hookdep.IngestTurns
	DeadLetters port.LedgerDeadLetters
	Locks       hookdep.Locker
}
