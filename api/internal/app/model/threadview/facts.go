package threadview

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	domainwait "github.com/char2cs/crowbar/api/internal/domain/terminal/wait"
)

type Facts struct {
	Space             string
	LiveRunner        *RunnerFacts
	AttachedSessionID string
	TerminalWait      domainwait.State
	Conversation      conversation.Conversation
	PendingMove       *move.Move
	Working           bool
	Version           int64
	Phase             string
}
