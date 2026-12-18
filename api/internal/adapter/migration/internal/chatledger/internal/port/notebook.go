package port

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type Notebook interface {
	Noted(key string) (migrate.Note, bool)
	Note(key string, n migrate.Note) error
}
