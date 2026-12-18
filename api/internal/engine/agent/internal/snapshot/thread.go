package snapshot

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type Thread struct {
	Record  record.Record
	Live    *session.Runner
	Phase   phase.Phase
	Version int64

	TerminalWait      transcript.AliasAgentTerminalWait
	AttachedSessionID string
	Ledger            LedgerFacts
}

func (t Thread) Conversation() (
	transcript.AliasLedgerConversation,
	bool,
) {
	provider := t.Record.ProviderID
	if t.Live != nil {
		provider = t.Live.ProviderID
	}
	conversation, ok := t.Ledger.Current[provider]
	return conversation, ok
}
