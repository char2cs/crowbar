package ledgercorpus

import (
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type Notes struct {
	Marks
	Notes map[string]migratetally.Note
}

func (n Notes) Noted(key string) (
	migratetally.Note,
	bool,
) {
	v, ok := n.Notes[key]
	return v, ok
}

func (n Notes) Note(
	key string,
	v migratetally.Note,
) error {
	n.Notes[key] = v
	return nil
}
