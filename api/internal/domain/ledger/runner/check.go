package runner

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func Check(r row.Row) error {
	if r.Kind == row.KindRunnerStarted {
		return row.CheckNamed(r, func(b Started) bool { return b.RunnerID != "" && b.Provider != "" })
	}
	return row.CheckNamed(r, func(b Exited) bool { return b.RunnerID != "" && b.Reason != "" })
}
