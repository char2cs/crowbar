package snapshot

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"

type threadState struct {
	record        thread.Record
	recordVersion int64
	loaded        bool
	version       int64
	facts         LedgerFacts
	hasFacts      bool
}
