package migration

import (
	"fmt"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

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
		return nil, fmt.Errorf("migration: handoff: %w", host.Error(s.imports.Release, *failure))
	}
	return handover.Records(s.imports.Release, *result.OK(), decodeEntry), nil
}

func decodeEntry(
	release handover.Release,
	handed cm.Tuple[string, cm.List[uint8]],
) record.Entry {
	return record.Entry{Key: handover.Text(release, handed.F0), Value: handover.Values(release, handed.F1)}
}
