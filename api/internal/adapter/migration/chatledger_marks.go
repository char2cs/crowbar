package migration

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type chatledgerMarks interface {
	Settled(key string) bool
	Marked(key string) (migrate.Counts, bool)
	Mark(key string, n migrate.Counts) error
}
