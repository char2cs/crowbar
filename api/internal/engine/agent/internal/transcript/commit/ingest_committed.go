package commit

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
)

type IngestCommitted struct {
	Fx    row.Effects
	Rows  []ledger.Row
	After ledger.State
}
