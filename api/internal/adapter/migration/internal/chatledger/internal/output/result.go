package output

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type Result struct {
	Rows    []ledger.Row
	Skipped []string
	LeftOut int
}
