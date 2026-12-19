package model

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/terminal"
)

type ThreadFacts struct {
	Space             string
	LiveRunner        *ThreadRunnerFacts
	AttachedSessionID string
	TerminalWait      terminal.Wait
	Conversation      ledger.Conversation
	PendingMove       *ledger.Move
	Working           bool
	Version           int64
	Phase             string
}
