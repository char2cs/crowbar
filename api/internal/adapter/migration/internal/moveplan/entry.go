package moveplan

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Entry struct {
	Key    string
	Counts migrate.Counts
	Thread thread.ID
	Folder string
}
