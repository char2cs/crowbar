package migration

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate"
)

type Source struct {
	imports Imports
}

func New(imports Imports) *Source {
	return &Source{imports: imports}
}

func (s *Source) Handoff() (
	entries []migrate.Entry,
	err error,
) {
	result := s.imports.Handoff()
	if failure := result.Err(); failure != nil {
		return nil, fmt.Errorf("migration: handoff: %w", guest.ErrorOf(*failure))
	}
	records := result.OK().Slice()
	entries = make([]migrate.Entry, 0, len(records))
	for _, record := range records {
		entries = append(entries, migrate.Entry{
			Key:   record.F0,
			Value: append([]byte(nil), record.F1.Slice()...),
		})
	}
	return entries, nil
}
