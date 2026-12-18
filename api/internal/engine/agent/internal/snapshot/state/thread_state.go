package state

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type ThreadState struct {
	Record        thread.Record
	RecordVersion int64
	Loaded        bool
	Version       int64
	Facts         LedgerFacts
	HasFacts      bool
}
