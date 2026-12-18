package view

import (
	"maps"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
)

func (v View) Checkpoints(
	n int,
	name string,
) (
	out count.Marks,
) {
	out = count.Marks{}
	for _, r := range v.records {
		if !r.IsCheckpointOf(n, name) {
			continue
		}
		if out[r.Key] == nil {
			out[r.Key] = count.Counts{}
		}
		out[r.Key].Add(r.Counts)
	}
	return out
}

func (v View) Notes(
	n int,
	name string,
) (
	out map[string]count.Note,
) {
	out = map[string]count.Note{}
	for _, r := range v.records {
		if r.IsNoteOf(n, name) {
			out[r.Key] = count.Note{Detail: r.Detail, Counts: maps.Clone(r.Counts)}
		}
	}
	return out
}

func (v View) Settled(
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
		case r.Kind == ledger.KindCheckpoint:
			since[r.Key] = true
		case r.Kind == ledger.KindStepDone && r.Outcome == ledger.OutcomeApplied:
			maps.Copy(out, since)
		}
	}
	return out
}
