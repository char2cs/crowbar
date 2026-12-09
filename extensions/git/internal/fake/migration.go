package fake

import "slices"

type Migration struct {
	faults  *Faults
	entries []HandoffEntry
}

func NewMigration(faults *Faults) *Migration {
	return &Migration{faults: faults}
}

func (m *Migration) Provide(entries ...HandoffEntry) {
	m.entries = append(m.entries, entries...)
}

func (m *Migration) Handoff() (
	entries []HandoffEntry,
	err error,
) {
	if err = m.faults.Trip(CallMigrationHandoff); err != nil {
		return nil, err
	}
	return slices.Clone(m.entries), nil
}
