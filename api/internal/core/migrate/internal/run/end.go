package run

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
)

type End struct {
	Run     string
	Outcome string
	Detail  string
}

func (e End) Record(
	at time.Time,
	layout int,
	counts count.Counts,
) ledger.Record {
	return ledger.Record{
		Kind: ledger.KindRunEnd, At: at, Run: e.Run, To: &layout, Counts: counts, Outcome: e.Outcome, Error: e.Detail,
	}
}
