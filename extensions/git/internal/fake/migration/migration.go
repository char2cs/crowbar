package migration

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
)

type Migration struct {
	faults  *fault.Faults
	entries []HandoffEntry
}

func NewMigration(faults *fault.Faults) *Migration {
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
