package migration

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type chatledgerEntry struct {
	row       ledger.Row
	rule      int
	legacySeq int64
	n         int
}
