package snapshot

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type ThreadState struct {
	Record        record.Record
	RecordVersion int64
	Loaded        bool
	Version       int64
	Facts         LedgerFacts
	HasFacts      bool
}
