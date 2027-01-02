package queue

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func Check(r row.Row) error {
	if r.Kind == row.KindPromptQueued {
		return row.CheckNamed(r, func(m Message) bool { return m.RequestID != "" })
	}
	return row.CheckNamed(r, func(h Hold) bool { return h.Phase == Held || h.Phase == Released })
}
