package migrate

import (
	"maps"
	"slices"
)

type ledgerView struct {
	records []record
}

func (v ledgerView) applied(
	n int,
	name string,
) bool {
	return slices.ContainsFunc(v.records, func(r record) bool {
		return r.Kind == kindStepDone && r.Outcome == outcomeApplied && r.Step == n && r.Name == name
	})
}

func (v ledgerView) doneIn(
	run string,
	n int,
) bool {
	return slices.ContainsFunc(v.records, func(r record) bool {
		return r.Kind == kindStepDone && r.Outcome == outcomeApplied && r.Run == run && r.Step == n
	})
}

func (v ledgerView) checkpoints(
	n int,
	name string,
) (
	out Marks,
) {
	out = Marks{}
	for _, r := range v.records {
		if !r.isCheckpointOf(n, name) {
			continue
		}
		if out[r.Key] == nil {
			out[r.Key] = Counts{}
		}
		out[r.Key].Add(r.Counts)
	}
	return out
}

func (v ledgerView) notes(
	n int,
	name string,
) (
	out map[string]Note,
) {
	out = map[string]Note{}
	for _, r := range v.records {
		if r.isNoteOf(n, name) {
			out[r.Key] = Note{Detail: r.Detail, Counts: maps.Clone(r.Counts)}
		}
	}
	return out
}

func (v ledgerView) settled(
	n int,
	name string,
) (
	out map[string]bool,
) {
	out = map[string]bool{}
	since := map[string]bool{}
	for _, r := range v.records {
		if r.Step != n || r.Name != name {
			continue
		}
		switch {
		case r.Kind == kindCheckpoint:
			since[r.Key] = true
		case r.Kind == kindStepDone && r.Outcome == outcomeApplied:
			maps.Copy(out, since)
		}
	}
	return out
}

func (v ledgerView) ended(
	r record,
) ledgerView {
	return ledgerView{records: append(slices.Clone(v.records), r)}
}

func (v ledgerView) danglingRun() (
	record,
	bool,
) {
	start, rest, ok := v.latestRun()
	if !ok || slices.ContainsFunc(rest, endsRun(start.Run)) {
		return record{}, false
	}
	return start, true
}

func (v ledgerView) backupInForce() record {
	for i := len(v.records) - 1; i >= 0; i-- {
		r := v.records[i]
		switch {
		case r.Kind == kindRunEnd && r.Outcome == outcomeCompleted:
			return record{}
		case r.Kind == kindBackup:
			return r
		}
	}
	return record{}
}

func (v ledgerView) lastRun() (
	sum RunSummary,
	ok bool,
) {
	start, rest, found := v.latestRun()
	if !found {
		return RunSummary{}, false
	}
	sum = RunSummary{
		ID:         start.Run,
		Version:    start.Version,
		Start:      start.At,
		LayoutFrom: layoutOf(start.From),
		Counts:     Counts{},
	}
	for _, r := range rest {
		if r.Run == start.Run {
			sum.fold(r)
		}
	}
	return sum, true
}

func (v ledgerView) latestRun() (
	record,
	[]record,
	bool,
) {
	for i := len(v.records) - 1; i >= 0; i-- {
		if v.records[i].Kind == kindRunStart {
			return v.records[i], v.records[i+1:], true
		}
	}
	return record{}, nil, false
}
