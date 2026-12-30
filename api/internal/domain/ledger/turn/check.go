package turn

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func Check(r row.Row) error {
	if r.Kind == row.KindTurnOwed {
		return row.CheckBody[Owed](r)
	}
	if r.Kind == row.KindTurnStarted {
		return row.CheckTurnNamed(r, func(Started) bool { return true })
	}
	if r.Kind == row.KindTurnEnded {
		return row.CheckTurnNamed(r, endedNamed)
	}
	return row.CheckTurnNamed(r, func(b Failed) bool { return b.Reason != "" })
}

func endedNamed(b Ended) bool {
	return b.Status == string(StatusDone) || b.Status == string(StatusInterrupted)
}
