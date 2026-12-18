package fixture

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type Notes struct {
	Marks
	Notes map[string]migrate.Note
}

func (n Notes) Noted(key string) (
	migrate.Note,
	bool,
) {
	v, ok := n.Notes[key]
	return v, ok
}

func (n Notes) Note(
	key string,
	v migrate.Note,
) error {
	n.Notes[key] = v
	return nil
}
