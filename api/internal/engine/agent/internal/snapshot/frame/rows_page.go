package frame

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type RowsPage struct {
	Rows []transcript.AliasLedgerRow `json:"rows"`
	From int64                       `json:"from"`
}
