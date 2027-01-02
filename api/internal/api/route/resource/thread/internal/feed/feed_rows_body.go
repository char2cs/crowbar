package feed

import (
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/work"
)

type feedRowsBody struct {
	Rows    []ledgerrow.Row `json:"rows"`
	From    int64           `json:"from"`
	More    bool            `json:"more"`
	Earlier *work.Earlier   `json:"earlier,omitempty"`
}
