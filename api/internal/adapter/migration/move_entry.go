package migration

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type moveEntry struct {
	key    string
	counts migrate.Counts
	thread thread.ID
	folder string
}
