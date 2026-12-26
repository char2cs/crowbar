package ask

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func Check(r row.Row) error {
	if r.Kind == row.KindAsk {
		return row.CheckNamed(r, func(b Ask) bool { return b.AskID != "" && b.Event != "" })
	}
	return row.CheckNamed(r, resolvedNamed)
}

func resolvedNamed(b Resolved) bool {
	known := []string{ResolutionAnswered, ResolutionProceeded, ResolutionRefused, ResolutionAbandoned}
	return b.AskID != "" && slices.Contains(known, b.Resolution)
}
