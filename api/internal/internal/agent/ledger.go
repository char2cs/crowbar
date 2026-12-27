package agent

import (
	"github.com/char2cs/crowbar/api/internal/internal/stack"

	engineagent "github.com/char2cs/crowbar/api/internal/engine/agent"
)

func agentLedger(
	in stack.Layers,
	ports *engineagent.Ports,
) {
	ledger := in.Adapters.Ledger()
	ports.Ledger = ledger
	ports.LedgerReader = ledger
	ports.LedgerSweep = ledger
	ports.LedgerSummaries = ledger
	ports.LedgerOwners = ledger
	ports.LedgerWindow = ledger
	ports.LedgerDeadLetters = ledger
	ports.LedgerFeed = ledger
}
