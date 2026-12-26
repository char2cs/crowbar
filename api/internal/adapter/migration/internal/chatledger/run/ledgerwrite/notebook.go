package ledgerwrite

import (
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type Notebook interface {
	Noted(key string) (migratetally.Note, bool)
	Note(key string, n migratetally.Note) error
}
