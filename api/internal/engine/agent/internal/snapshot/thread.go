package snapshot

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Thread struct {
	Record  thread.Record
	Live    *model.Runner
	Phase   thread.LivePhase
	Version int64

	TerminalWait      domain.AgentTerminalWait
	AttachedSessionID string
	Ledger            LedgerFacts
}

func (t Thread) Conversation() (
	ledger.Conversation,
	bool,
) {
	provider := t.Record.ProviderID
	if t.Live != nil {
		provider = t.Live.ProviderID
	}
	conversation, ok := t.Ledger.Current[provider]
	return conversation, ok
}
