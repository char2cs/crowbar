package model

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type ThreadFacts struct {
	Space             string
	LiveRunner        *ThreadRunnerFacts
	AttachedSessionID string
	TerminalWait      domain.AgentTerminalWait
	Conversation      ledger.Conversation
	PendingMove       *ledger.Move
	Working           bool
	Version           int64
	Phase             string
}
