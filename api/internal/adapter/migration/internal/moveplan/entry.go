package moveplan

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
)

type Entry struct {
	Key    string
	Counts migrate.Counts
	Thread domain.ThreadID
	Folder string
}
