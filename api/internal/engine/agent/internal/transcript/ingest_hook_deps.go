package transcript

import "github.com/char2cs/crowbar/api/internal/engine/agent/port"

type IngestHookDeps struct {
	Runners     port.RunnerLookup
	Agents      port.HookAgents
	Turns       IngestTurns
	DeadLetters port.LedgerDeadLetters
	Locks       Locker
}
