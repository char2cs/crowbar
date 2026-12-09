package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

const (
	LedgerPromptStatusPending   = ledger.PromptStatusPending
	LedgerPromptStatusDelivered = ledger.PromptStatusDelivered
	LedgerPromptStatusSettled   = ledger.PromptStatusSettled
)
