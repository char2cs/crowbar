package migration

import (
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type FolderThread struct {
	ID     thread.ID
	Space  string
	Folder string
	Cwd    string
}
