package migration

import (
	"errors"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	binding "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/migration"
	hostmigration "github.com/char2cs/crowbar/extensions/git/internal/host/migration"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
)

type Migration struct {
	faults  *fault.Fake
	entries []HandoffEntry
}

func NewMigration(faults *fault.Fake) *Migration {
	return &Migration{faults: faults}
}

func (m *Migration) Provide(entries ...HandoffEntry) {
	m.entries = append(m.entries, entries...)
}

func (m *Migration) Handoff() (
	entries []HandoffEntry,
	err error,
) {
	if err = m.faults.Trip(fault.CallMigrationHandoff); err != nil {
		return nil, err
	}
	return slices.Clone(m.entries), nil
}

func Table(source *Migration) hostmigration.Imports {
	return hostmigration.Imports{Release: handover.Free, Handoff: func() cm.Result[binding.ErrorShape, cm.List[cm.Tuple[string, cm.List[uint8]]], binding.Error] {
		entries, err := source.Handoff()
		if err != nil {
			var failure fault.Error
			errors.As(err, &failure)
			return cm.Err[cm.Result[binding.ErrorShape, cm.List[cm.Tuple[string, cm.List[uint8]]], binding.Error]](fault.Wire(failure))
		}
		records := make([]cm.Tuple[string, cm.List[uint8]], 0, len(entries))
		for _, entry := range entries {
			records = append(records, cm.Tuple[string, cm.List[uint8]]{F0: entry.Name, F1: cm.ToList(entry.Data)})
		}
		return cm.OK[cm.Result[binding.ErrorShape, cm.List[cm.Tuple[string, cm.List[uint8]]], binding.Error]](cm.ToList(records))
	}}
}
