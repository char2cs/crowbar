package deadletter

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter/ledgerlock"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type IngestHookDeps struct {
	Runners     port.RunnerLookup
	Agents      port.HookAgents
	Turns       ledgerlock.IngestTurns
	DeadLetters port.LedgerDeadLetters
	Locks       ledgerlock.Locker
}
