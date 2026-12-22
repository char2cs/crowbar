package outcome

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
)

type View struct {
	records []ledger.Record
}

func Of(
	records []ledger.Record,
) View {
	return View{records: records}
}

func (v View) Applied(
	n int,
	name string,
) bool {
	return slices.ContainsFunc(v.records, func(r ledger.Record) bool {
		return r.Kind == ledger.KindStepDone && r.Outcome == ledger.OutcomeApplied && r.Step == n && r.Name == name
	})
}

func (v View) DoneIn(
	run string,
	n int,
) bool {
	return slices.ContainsFunc(v.records, func(r ledger.Record) bool {
		return r.Kind == ledger.KindStepDone && r.Outcome == ledger.OutcomeApplied && r.Run == run && r.Step == n
	})
}

func (v View) Ended(
	r ledger.Record,
) View {
	return View{records: append(slices.Clone(v.records), r)}
}
