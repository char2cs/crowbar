package commit

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
)

type IngestCommitted struct {
	Fx    ingest.Effects
	Rows  []ledger.Row
	After ledger.State
	Held  answer.Delivery
}
