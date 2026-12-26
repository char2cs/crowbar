package feedview

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type RowsPage struct {
	Rows []row.Row `json:"rows"`
	From int64     `json:"from"`
}
