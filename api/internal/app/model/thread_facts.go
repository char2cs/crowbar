package model

import (
	ledgerconversation "github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/terminal"
)

type ThreadFacts struct {
	Space             string
	LiveRunner        *ThreadRunnerFacts
	AttachedSessionID string
	TerminalWait      terminal.Wait
	Conversation      ledgerconversation.Conversation
	PendingMove       *move.Move
	Working           bool
	Version           int64
	Phase             string
}
