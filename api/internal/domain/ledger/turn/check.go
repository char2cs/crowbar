package turn

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func Check(r row.Row) error {
	switch r.Kind {
	case row.KindTurnStarted:
		return row.CheckTurnNamed(r, func(Started) bool { return true })
	case row.KindTurnEnded:
		return row.CheckTurnNamed(r, endedNamed)
	}
	return row.CheckTurnNamed(r, func(b Failed) bool { return b.Reason != "" })
}

func endedNamed(b Ended) bool {
	return b.Status == string(StatusDone) || b.Status == string(StatusInterrupted)
}
