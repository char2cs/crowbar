package moveplan

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Entry struct {
	Key    string
	Counts tally.Counts
	Thread thread.ID
	Folder string
}
