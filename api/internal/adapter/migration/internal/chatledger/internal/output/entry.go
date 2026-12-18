package output

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type Entry struct {
	Row       ledger.Row
	Rule      int
	LegacySeq int64
	N         int
}
