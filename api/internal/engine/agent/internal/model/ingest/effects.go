package ingest

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest/delta"
)

type Effects struct {
	Reply   []byte
	HoldAsk string
	Live    *delta.RowDraftDelta
	Ended   string
	Title   string
	Unbound string
	Bound   string
}
