package migration

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type chatledgerRecorded struct {
	marked func(key string) (migrate.Counts, bool)
	noted  func(key string) (migrate.Note, bool)
}
