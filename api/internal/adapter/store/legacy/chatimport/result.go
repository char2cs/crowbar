package chatimport

import (
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Result struct {
	Rows    []ledgerrow.Row
	Skipped []string
	LeftOut int
}
