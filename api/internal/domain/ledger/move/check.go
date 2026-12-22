package move

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func Check(r row.Row) error {
	return row.CheckNamed(r, func(b Move) bool {
		targeted := !b.Open() || b.To != ""
		return b.RequestID != "" && knownPhase(b.Phase) && targeted
	})
}
