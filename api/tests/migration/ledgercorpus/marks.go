package ledgercorpus

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type Marks map[string]tally.Counts

func (m Marks) Settled(string) bool { return false }

func (m Marks) Marked(key string) (
	tally.Counts,
	bool,
) {
	n, ok := m[key]
	return n, ok
}

func (m Marks) Mark(
	key string,
	n tally.Counts,
) error {
	m[key] = n
	return nil
}

func (m Marks) Noted(string) (
	tally.Note,
	bool,
) {
	return tally.Note{}, false
}

func (m Marks) Note(
	string,
	tally.Note,
) error {
	return nil
}
