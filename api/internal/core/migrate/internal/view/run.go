package view

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/run"
)

func endsRun(
	id string,
) func(ledger.Record) bool {
	return func(r ledger.Record) bool {
		return r.Kind == ledger.KindRunEnd && r.Run == id
	}
}

func (v View) CompletedAt(
	layout int,
) bool {
	return slices.ContainsFunc(v.records, func(r ledger.Record) bool {
		return r.Kind == ledger.KindRunEnd && r.Outcome == ledger.OutcomeCompleted && ledger.LayoutOf(r.To) >= layout
	})
}

func (v View) DanglingRun() (
	ledger.Record,
	bool,
) {
	start, rest, ok := v.latestRun()
	if !ok || slices.ContainsFunc(rest, endsRun(start.Run)) {
		return ledger.Record{}, false
	}
	return start, true
}

func (v View) BackupInForce() ledger.Record {
	for i := len(v.records) - 1; i >= 0; i-- {
		r := v.records[i]
		switch {
		case r.Kind == ledger.KindRunEnd && r.Outcome == ledger.OutcomeCompleted:
			return ledger.Record{}
		case r.Kind == ledger.KindBackup:
			return r
		}
	}
	return ledger.Record{}
}

func (v View) LastRun() (
	sum run.Summary,
	ok bool,
) {
	start, rest, found := v.latestRun()
	if !found {
		return run.Summary{}, false
	}
	sum = run.Summary{
		ID:         start.Run,
		Version:    start.Version,
		Start:      start.At,
		LayoutFrom: ledger.LayoutOf(start.From),
		Counts:     count.Counts{},
	}
	for _, r := range rest {
		if r.Run == start.Run {
			sum.Fold(r)
		}
	}
	return sum, true
}

func (v View) latestRun() (
	ledger.Record,
	[]ledger.Record,
	bool,
) {
	for i := len(v.records) - 1; i >= 0; i-- {
		if v.records[i].Kind == ledger.KindRunStart {
			return v.records[i], v.records[i+1:], true
		}
	}
	return ledger.Record{}, nil, false
}
