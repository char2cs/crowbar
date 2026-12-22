package chatimport

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Entry struct {
	Row       row.Row
	Rule      int
	LegacySeq int64
	N         int
}
