package fixture

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type Marks map[string]migrate.Counts

func (m Marks) Settled(string) bool { return false }

func (m Marks) Marked(key string) (
	migrate.Counts,
	bool,
) {
	n, ok := m[key]
	return n, ok
}

func (m Marks) Mark(
	key string,
	n migrate.Counts,
) error {
	m[key] = n
	return nil
}

func (m Marks) Noted(string) (
	migrate.Note,
	bool,
) {
	return migrate.Note{}, false
}

func (m Marks) Note(
	string,
	migrate.Note,
) error {
	return nil
}
