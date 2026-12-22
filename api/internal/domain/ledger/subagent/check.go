package subagent

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func Check(r row.Row) error {
	return row.CheckNamed(r, func(b Body) bool { return named(r, b) })
}

func named(
	r row.Row,
	b Body,
) bool {
	identified := r.Scope != "" || b.SpawnToolID != ""
	phases := []string{Start, Bound, Resume, Result, Stop}
	boundNamesBoth := b.Phase != Bound || r.Scope != "" && b.SpawnToolID != ""
	resumeNamesScope := b.Phase != Resume || r.Scope != ""
	return identified && slices.Contains(phases, b.Phase) && boundNamesBoth && resumeNamesScope
}
