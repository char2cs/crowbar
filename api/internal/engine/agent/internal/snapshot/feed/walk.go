package feed

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type walk struct {
	trail  *ledger.Trail
	run    *ledger.Run
	caps   ledger.PreviewCaps
	budget int64
	spent  bool
	found  []ledger.Row
}

func (w *walk) goesOn() bool { return w.carries() || w.run.Open() }

func (w *walk) carries() bool { return !w.spent && !w.trail.Complete() }

func (w *walk) take(
	earlier []ledger.Row,
) {
	carries := w.carries()
	for _, row := range earlier {
		w.run.Follow(row)
		if carries && w.trail.Wants(row) {
			w.trail.Follow(row)
			w.carry(ledger.Preview(row, w.caps))
		}
	}
}

func (w *walk) carry(
	row ledger.Row,
) {
	w.budget -= int64(len(row.Body))
	w.spent = w.spent || w.budget < 0
	if !w.spent {
		w.found = append(w.found, row)
	}
}

func (w *walk) carried() (
	rows []ledger.Row,
) {
	rows = append([]ledger.Row{}, w.found...)
	slices.Reverse(rows)
	return rows
}
