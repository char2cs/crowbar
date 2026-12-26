package deadletter

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter/ledgerlock"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/runner"
)

type IngestHookDeps struct {
	Runners     runner.Lookup
	Agents      port.HookAgents
	Turns       ledgerlock.IngestTurns
	DeadLetters deadletter.Store
	Locks       ledgerlock.Locker
}
