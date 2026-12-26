package feed

import (
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type feedRowsBody struct {
	Rows []ledgerrow.Row `json:"rows"`
	From int64           `json:"from"`
	More bool            `json:"more"`
}
