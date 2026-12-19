package thread

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type feedRowsBody struct {
	Rows []ledger.Row `json:"rows"`
	From int64        `json:"from"`
	More bool         `json:"more"`
}
