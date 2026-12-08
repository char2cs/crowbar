package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

type ingestCommitted struct {
	fx    RowEffects
	rows  []ledger.Row
	after ledger.State
}
