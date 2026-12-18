package frame

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type RowsPage struct {
	Rows []ledger.Row `json:"rows"`
	From int64        `json:"from"`
}
