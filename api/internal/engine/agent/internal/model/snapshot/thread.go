package snapshot

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

type Thread struct {
	Record  record.Record
	Live    *model.Runner
	Phase   model.Phase
	Version int64

	TerminalWait      terminal.Wait
	AttachedSessionID string
	Ledger            LedgerFacts
}

func (t Thread) Conversation() (
	session.Conversation,
	bool,
) {
	provider := t.Record.ProviderID
	if t.Live != nil {
		provider = t.Live.ProviderID
	}
	conversation, ok := t.Ledger.Current[provider]
	return conversation, ok
}
