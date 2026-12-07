package migration

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type chatledgerNotebook interface {
	Noted(key string) (migrate.Note, bool)
	Note(key string, n migrate.Note) error
}
