package frame

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type RowsPage struct {
	Rows    []ledger.Row        `json:"rows"`
	From    int64               `json:"from"`
	Earlier *ledger.EarlierWork `json:"earlier,omitempty"`
}
