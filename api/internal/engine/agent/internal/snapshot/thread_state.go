package snapshot

import (
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type threadState struct {
	record        threadrecord.Record
	recordVersion int64
	loaded        bool
	version       int64
	facts         LedgerFacts
	hasFacts      bool
}
