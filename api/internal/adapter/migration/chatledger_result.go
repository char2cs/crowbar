package migration

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type ChatledgerResult struct {
	Rows    []ledger.Row
	Skipped []string
	LeftOut int
}
