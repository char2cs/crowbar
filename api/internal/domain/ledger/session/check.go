package session

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func Check(r row.Row) error {
	if r.Kind == row.KindSessionBound {
		return row.CheckNamed(r, boundNamed)
	}
	return row.CheckNamed(r, func(b Lost) bool { return b.Provider != "" && b.SessionID != "" })
}

func boundNamed(b Bound) bool {
	identified := b.Provider != "" && b.SessionID != ""
	knownCause := b.Cause == CauseAssigned || b.Cause == CauseAnnounced || b.Cause == CauseFresh || b.Cause == CauseCleared
	movedFromOwner := b.Cause == CauseMoved && b.From != ""
	return identified && (knownCause || movedFromOwner)
}
