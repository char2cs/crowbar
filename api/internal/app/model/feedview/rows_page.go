package feedview

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/work"
)

type RowsPage struct {
	Rows    []row.Row     `json:"rows"`
	From    int64         `json:"from"`
	Earlier *work.Earlier `json:"earlier,omitempty"`
}
