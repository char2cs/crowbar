package migration

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/host"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/record"
)

type importedSource struct {
	imports Imports
}

func New(imports Imports) Source {
	return &importedSource{imports: imports}
}

func (s *importedSource) Handoff() (
	entries []record.Entry,
	err error,
) {
	result := s.imports.Handoff()
	if failure := result.Err(); failure != nil {
		return nil, fmt.Errorf("migration: handoff: %w", host.Error(*failure))
	}
	records := result.OK().Slice()
	entries = make([]record.Entry, 0, len(records))
	for _, recordValue := range records {
		entries = append(entries, record.Entry{
			Key:   recordValue.F0,
			Value: append([]byte(nil), recordValue.F1.Slice()...),
		})
	}
	return entries, nil
}
